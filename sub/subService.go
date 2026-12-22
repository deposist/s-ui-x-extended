package sub

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/logger"
	"github.com/deposist/s-ui-x-extended/service"
	"github.com/deposist/s-ui-x-extended/util"

	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"
)

type SubService struct {
	service.SettingService
	LinkService
}

func (s *SubService) GetSubs(subId string) (*string, []string, error) {
	if err := formatLink.checkEnabled(&s.SettingService); err != nil {
		return nil, nil, err
	}
	revision := subscriptionCacheRevision()
	now := time.Now()
	cacheKey := subscriptionCacheKey{formatLink, subId}
	if body, headers, ok := subscriptionCacheGet(cacheKey, now); ok {
		return &body, headers, nil
	}
	client, err := s.getClientBySubId(subId)
	if err != nil {
		return nil, nil, err
	}

	cfg := cachedSubDisplaySettings(&s.SettingService, time.Now())

	clientInfo := ""
	if cfg.showInfo {
		clientInfo = s.getClientInfo(client)
	}
	if cfg.nameInRemark {
		clientInfo = " " + client.Name + clientInfo
	}

	linkType := "all"
	if client.LocalDepleted {
		linkType = "external"
	}
	linksArray := s.LinkService.collectLinks(&client.Links, linkType, clientInfo)
	// Every node the client is assigned to publishes its own links, so the
	// subscription covers the main server and the fleet in one document. These
	// are derived from the node's announced inventory, never cached on the
	// client row, so a node's address change takes effect without touching it.
	nodeLinks, linkDeadline := service.ClientNodeLinksWithDeadline(client)
	for _, nodeLink := range nodeLinks {
		linksArray = append(linksArray, s.LinkService.addClientInfo(nodeLink["uri"], clientInfo))
	}
	result := strings.Join(linksArray, "\n")

	headers := buildClientHeaders(client, cfg)

	if cfg.encode {
		result = base64.StdEncoding.EncodeToString([]byte(result))
	}

	if client.SubSecret == subId {
		subscriptionCacheSet(cacheKey, result, headers, now, revision, linkDeadline)
	}
	return &result, headers, nil
}

func (j *SubService) getClientBySubId(subId string) (*model.Client, error) {
	db := database.GetDB()
	client := &model.Client{}
	err := db.Model(model.Client{}).Where("enable = true and sub_secret = ?", subId).First(client).Error
	if err == nil {
		return client, j.ensureClientSubSecret(db, client)
	}
	if !database.IsNotFound(err) {
		return nil, err
	}
	required, err := j.SettingService.GetSubSecretRequired()
	if err != nil {
		return nil, err
	}
	if required {
		return nil, gorm.ErrRecordNotFound
	}
	// Legacy name-based lookup, active only when the admin has disabled required
	// sub-secrets. Client names are admin-chosen and often guessable, so this
	// fallback allows unauthenticated enumeration of other clients' configs by
	// name. Warn whenever it actually serves a config so the operator is aware
	// the insecure mode is on (enable required sub-secrets to close it).
	err = db.Model(model.Client{}).Where("enable = true and name = ?", subId).First(client).Error
	if err != nil {
		return nil, err
	}
	logger.Warning("sub: served config via legacy name lookup (subSecretRequired is OFF). Enable required sub-secrets to prevent name-based enumeration")
	return client, j.ensureClientSubSecret(db, client)
}

func buildClientHeaders(client *model.Client, cfg subDisplaySettings) []string {
	headers := util.GetHeaders(client, cfg.updates)
	if cfg.title != "" {
		headers[2] = cfg.title
	}
	headers = append(headers, cfg.supportURL, cfg.profileURL, cfg.announce)
	return headers
}

func (s *SubService) getClientInfo(c *model.Client) string {
	var result []string
	if c.Volume > 0 {
		// Subtract one counter at a time so a large total cannot wrap around.
		remaining := max(c.Volume-max(c.Up, 0), 0)
		remaining = max(remaining-max(c.Down, 0), 0)
		result = append(result, s.formatTraffic(remaining)+" left")
	}
	if c.Expiry > 0 {
		seconds := c.Expiry - time.Now().Unix()
		const day = 24 * 60 * 60
		switch {
		case seconds <= 0:
			result = append(result, "expired")
		case seconds < day:
			result = append(result, "less than 1 day left")
		case seconds < 2*day:
			result = append(result, "1 day left")
		default:
			result = append(result, fmt.Sprintf("%d days left", seconds/day))
		}
	}
	if len(result) == 0 {
		return " (unlimited)"
	}
	return " (" + strings.Join(result, ", ") + ")"
}

func (s *SubService) formatTraffic(trafficBytes int64) string {
	units := [...]string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
	size := float64(trafficBytes)
	unit := 0
	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}
	return fmt.Sprintf("%.2f%s", size, units[unit])
}

func (s *SubService) ensureClientSubSecret(db *gorm.DB, client *model.Client) error {
	if client.SubSecret != "" {
		return nil
	}
	secret, err := uuid.NewV4()
	if err != nil {
		return err
	}
	candidate := secret.String()
	result := db.Model(model.Client{}).
		Where("id = ? AND (sub_secret = ? OR sub_secret IS NULL)", client.Id, "").
		Update("sub_secret", candidate)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		client.SubSecret = candidate
		return nil
	}
	var persisted model.Client
	if err := db.Model(model.Client{}).
		Select("sub_secret").
		Where("id = ?", client.Id).
		First(&persisted).Error; err != nil {
		return err
	}
	if persisted.SubSecret == "" {
		return fmt.Errorf("sub_secret was not persisted for client %d", client.Id)
	}
	client.SubSecret = persisted.SubSecret
	return nil
}
