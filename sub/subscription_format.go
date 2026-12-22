package sub

import (
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/deposist/s-ui-x-extended/service"
)

type subscriptionFormat string

const (
	formatLink  subscriptionFormat = "link"
	formatJSON  subscriptionFormat = "json"
	formatClash subscriptionFormat = "clash"
)

var errSubscriptionDisabled = errors.New("subscription format disabled")

func (f subscriptionFormat) contentType() string {
	switch f {
	case formatJSON:
		return "application/json"
	case formatClash:
		return "application/yaml"
	default:
		return "text/plain; charset=utf-8"
	}
}

// Check the selected format before serving even a cached response.
func (f subscriptionFormat) checkEnabled(settings *service.SettingService) error {
	var enabled bool
	var err error
	switch f {
	case formatLink:
		enabled, err = settings.GetSubLinkEnable()
	case formatJSON:
		enabled, err = settings.GetSubJsonEnable()
	case formatClash:
		enabled, err = settings.GetSubClashEnable()
	}
	if err != nil {
		return err
	}
	if !enabled {
		return errSubscriptionDisabled
	}
	return nil
}

// Only explicit media types opt clients into a structured profile. Browsers
// and generic subscription readers commonly send */* for a list of links.
func negotiatedFormat(r *http.Request) subscriptionFormat {
	var best subscriptionFormat
	var bestQuality float64
	var yamlExcluded bool
	for _, field := range r.Header.Values("Accept") {
		for item := range strings.SplitSeq(field, ",") {
			mediaType, params, err := mime.ParseMediaType(item)
			if err != nil {
				continue
			}
			var format subscriptionFormat
			switch mediaType {
			case "application/json":
				format = formatJSON
			case "application/yaml", "text/yaml":
				format = formatClash
			case "text/plain":
				format = formatLink
			default:
				continue
			}
			quality := 1.0
			if value, ok := params["q"]; ok {
				quality, err = strconv.ParseFloat(value, 64)
				if err != nil || quality < 0 || quality > 1 {
					continue
				}
				if quality == 0 && format == formatClash {
					yamlExcluded = true
				}
			}
			if quality > bestQuality {
				best, bestQuality = format, quality
			}
		}
	}
	if best != "" {
		return best
	}
	if !yamlExcluded && strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.UserAgent())), "clash") {
		return formatClash
	}
	return formatLink
}
