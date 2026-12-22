package sub

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/logger"
	"github.com/deposist/s-ui-x-extended/network"
	"github.com/deposist/s-ui-x-extended/service"
	"github.com/deposist/s-ui-x-extended/util"

	"github.com/gin-gonic/gin"
)

// --- /sub enumeration detection (D-1, MITRE T1190) ---
// The /sub surface is semi-public and previously had zero audit coverage, so
// subscription-token scraping / sub-id guessing left no trace. Invalid sub-id
// lookups are counted per source IP; crossing a threshold within a window emits
// a single throttled warn audit event (debounced so a scanner cannot flood the
// audit log itself).
const (
	subEnumWindow    = 15 * time.Minute
	subEnumThreshold = 10
	subEnumMaxKeys   = 4096
)

type subEnumState struct {
	count     int
	windowAt  time.Time
	alertedAt time.Time
}

var (
	subEnumMu   sync.Mutex
	subEnumByIP = map[string]subEnumState{}
)

func noteSubNotFound(ip string) {
	if ip == "" {
		return
	}
	subEnumMu.Lock()
	now := time.Now()
	st := subEnumByIP[ip]
	if st.windowAt.IsZero() || now.Sub(st.windowAt) > subEnumWindow {
		st = subEnumState{windowAt: now}
	}
	st.count++
	alert := st.count >= subEnumThreshold && now.Sub(st.alertedAt) > subEnumWindow
	if alert {
		st.alertedAt = now
	}
	if _, exists := subEnumByIP[ip]; !exists && len(subEnumByIP) >= subEnumMaxKeys {
		for candidate, state := range subEnumByIP {
			if now.Sub(state.windowAt) > subEnumWindow {
				delete(subEnumByIP, candidate)
			}
		}
		if len(subEnumByIP) >= subEnumMaxKeys {
			subEnumMu.Unlock()
			return
		}
	}
	subEnumByIP[ip] = st
	count := st.count
	subEnumMu.Unlock()

	if alert {
		_ = (&service.AuditService{}).Record(service.AuditEvent{
			Actor:    "anonymous",
			Event:    "sub_enumeration",
			Resource: "sub",
			Severity: service.AuditSeverityWarn,
			IP:       ip,
			Details:  map[string]any{"invalidLookups": count, "windowMinutes": int(subEnumWindow.Minutes())},
		})
	}
}

type SubHandler struct {
	service.SettingService
	SubService
	JsonService
	ClashService
}

const maxSubscriptionHeaderBytes = 512

func NewSubHandler(g *gin.RouterGroup) {
	a := &SubHandler{}
	a.initRouter(g)
}

func (s *SubHandler) initRouter(g *gin.RouterGroup) {
	g.Use(rateLimitMiddleware())
	s.register(g, "/:subid", "")
	s.register(g, "/json/:subid", formatJSON)
	s.register(g, "/clash/:subid", formatClash)
}

func (s *SubHandler) register(g *gin.RouterGroup, path string, fixed subscriptionFormat) {
	g.Match([]string{http.MethodGet, http.MethodHead}, path, func(c *gin.Context) {
		format := fixed
		if format == "" {
			if query, ok := c.GetQuery("format"); ok {
				format = subscriptionFormat(query)
				if format != formatJSON && format != formatClash {
					subscriptionError(c, http.StatusBadRequest)
					return
				}
			} else {
				c.Writer.Header().Add("Vary", "Accept, User-Agent")
				format = negotiatedFormat(c.Request)
			}
		}
		s.serve(c, format)
	})
}

func (s *SubHandler) serve(c *gin.Context, format subscriptionFormat) {
	subID := c.Param("subid")
	if c.Request.Method == http.MethodHead {
		if err := format.checkEnabled(&s.SettingService); err != nil {
			s.writeError(c, err)
			return
		}
		client, err := s.SubService.getClientBySubId(subID)
		if err != nil {
			s.writeError(c, err)
			return
		}
		s.addHeaders(c, buildClientHeaders(client, cachedSubDisplaySettings(&s.SettingService, time.Now())))
		c.Header("Content-Type", format.contentType())
		c.Status(http.StatusOK)
		return
	}

	var result *string
	var headers []string
	var err error
	switch format {
	case formatJSON:
		result, headers, err = s.JsonService.GetJson(subID, "json")
	case formatClash:
		result, headers, err = s.ClashService.GetClash(subID)
	case formatLink:
		result, headers, err = s.SubService.GetSubs(subID)
	}
	if err != nil || result == nil {
		s.writeError(c, err)
		return
	}
	s.addHeaders(c, headers)
	c.Header("Content-Type", format.contentType())
	c.String(http.StatusOK, *result)
}

func (s *SubHandler) addHeaders(c *gin.Context, headers []string) {
	if len(headers) < 3 {
		return
	}
	headers = safeSubscriptionHeaders(headers)
	c.Writer.Header().Set("Subscription-Userinfo", headers[0])
	c.Writer.Header().Set("Profile-Update-Interval", headers[1])
	c.Writer.Header().Set("Profile-Title", headers[2])
	if len(headers) > 3 && headers[3] != "" {
		c.Writer.Header().Set("Support-Url", headers[3])
	}
	if len(headers) > 4 && headers[4] != "" {
		c.Writer.Header().Set("Profile-Web-Page-Url", headers[4])
	}
	if len(headers) > 5 && headers[5] != "" {
		c.Writer.Header().Set("Profile-Announcement", headers[5])
	}
}

func (s *SubHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errSubscriptionDisabled):
		subscriptionError(c, http.StatusNotFound)
	case database.IsNotFound(err):
		noteSubNotFound(network.ClientIP(c.Request))
		subscriptionError(c, http.StatusNotFound)
	default:
		logger.Error(err)
		subscriptionError(c, http.StatusBadRequest)
	}
}

func subscriptionError(c *gin.Context, status int) {
	c.Header("Content-Type", "text/plain; charset=utf-8")
	if c.Request.Method == http.MethodHead {
		c.Status(status)
	} else if status == http.StatusNotFound {
		c.String(status, "Not Found")
	} else {
		c.String(status, "Error!")
	}
}

func safeSubscriptionHeaders(headers []string) []string {
	safe := make([]string, len(headers))
	for i, header := range headers {
		safe[i] = util.SafeHeader(header, maxSubscriptionHeaderBytes)
	}
	return safe
}
