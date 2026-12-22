package api

import (
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/deposist/s-ui-x-extended/logger"
	"github.com/deposist/s-ui-x-extended/network"
	"github.com/deposist/s-ui-x-extended/service"
	"github.com/deposist/s-ui-x-extended/util/redact"

	"github.com/gin-gonic/gin"
)

type Msg struct {
	Success bool        `json:"success"`
	Msg     string      `json:"msg"`
	Obj     interface{} `json:"obj"`
}

func getRemoteIp(c *gin.Context) string {
	return network.ClientIP(c.Request)
}

// RequestIsHTTPS reports whether the request arrived over HTTPS, trusting
// X-Forwarded-Proto only when the peer is a configured trusted proxy. Exported
// so the security-headers middleware can reuse this gated check for its HSTS
// decision (a spoofed X-Forwarded-Proto from an untrusted client must not
// trigger HSTS).
func RequestIsHTTPS(c *gin.Context) bool {
	return network.RequestIsHTTPS(c.Request)
}

// cookieSameSiteNoneRequested reports whether the operator asked for
// SameSite=None session cookies via SUI_COOKIE_SAMESITE=none.
//
// This is needed when the panel is embedded in a cross-site iframe. CSRF
// protection remains enforced independently through the X-CSRF-Token header.
func cookieSameSiteNoneRequested() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("SUI_COOKIE_SAMESITE")), "none")
}

func resolveCookieSecure(c *gin.Context, settingService *service.SettingService) bool {
	if cookieSameSiteNoneRequested() {
		// Browsers reject SameSite=None cookies unless Secure is also set.
		return true
	}
	if settingService != nil {
		forceSecure, err := settingService.GetForceCookieSecure()
		if err != nil {
			logger.Warning("invalid forceCookieSecure setting:", err)
		} else if forceSecure {
			return true
		}

		if webURI, err := settingService.GetWebURI(); err == nil {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(webURI)), "https://") {
				return true
			}
		} else {
			logger.Warning("unable to get webURI:", err)
		}

	}
	return RequestIsHTTPS(c)
}

// resolveCookieSameSite returns the SameSite mode for session cookies. It is
// Lax by default, Strict when the sessionSameSiteStrict setting is enabled, and
// None when SUI_COOKIE_SAMESITE=none opts into cross-site iframe embedding.
func resolveCookieSameSite(settingService *service.SettingService) http.SameSite {
	if cookieSameSiteNoneRequested() {
		return http.SameSiteNoneMode
	}
	if settingService != nil {
		strict, err := settingService.GetSessionSameSiteStrict()
		if err != nil {
			logger.Warning("invalid sessionSameSiteStrict setting:", err)
		} else if strict {
			return http.SameSiteStrictMode
		}
	}
	return http.SameSiteLaxMode
}

func getHostname(c *gin.Context) string {
	host := c.Request.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return host
}

func jsonMsg(c *gin.Context, msg string, err error) {
	jsonMsgObj(c, msg, nil, err)
}

func jsonObj(c *gin.Context, obj interface{}, err error) {
	jsonMsgObj(c, "", obj, err)
}

// jsonMsgObj writes the standard API envelope (Msg) at HTTP 200 with a success
// flag. This SPA contract is intentional: business/validation errors are
// conveyed as {success:false, msg} at HTTP 200 (the frontend reads the flag),
// not via HTTP status codes; transport-level handlers that genuinely need real
// status codes (xuiImportError, telegram backup) set them explicitly. The
// client-facing error text is redacted to avoid leaking paths/SQL/internals;
// the full error is still logged server-side.
func jsonMsgObj(c *gin.Context, msg string, obj interface{}, err error) {
	m := Msg{
		Obj: obj,
	}
	if err == nil {
		m.Success = true
		if msg != "" {
			m.Msg = msg
		}
	} else {
		m.Success = false
		m.Msg = msg + ": " + redact.String(err.Error())
		logger.Warning("failed :", err)
	}
	c.JSON(http.StatusOK, m)
}

func pureJsonMsg(c *gin.Context, success bool, msg string) {
	if success {
		c.JSON(http.StatusOK, Msg{
			Success: true,
			Msg:     msg,
		})
	} else {
		c.JSON(http.StatusOK, Msg{
			Success: false,
			Msg:     msg,
		})
	}
}

func checkLogin(c *gin.Context) {
	if SessionRequiresPasswordReset(c) {
		if passwordResetAllowedPath(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, Msg{Success: false, Msg: service.ErrForcePasswordReset.Error(), Obj: gin.H{"forcePasswordReset": true}})
		c.Abort()
		return
	}
	if !IsLogin(c) {
		if c.GetHeader("X-Requested-With") == "XMLHttpRequest" {
			pureJsonMsg(c, false, "Invalid login")
		} else {
			c.Redirect(http.StatusTemporaryRedirect, loginRedirectPath())
		}
		c.Abort()
	} else {
		c.Next()
	}
}

func passwordResetAllowedPath(method string, path string) bool {
	webPath, err := (&service.SettingService{}).GetWebPath()
	if err != nil {
		webPath = "/"
	}
	switch path {
	case joinURL(webPath, "api/csrf"):
		return method == http.MethodGet
	case joinURL(webPath, "api/changePass"), joinURL(webPath, "api/logout"):
		return method == http.MethodPost
	default:
		return false
	}
}

func loginRedirectPath() string {
	webPath, err := (&service.SettingService{}).GetWebPath()
	if err != nil || webPath == "" {
		return "/login"
	}
	return strings.TrimRight(webPath, "/") + "/login"
}
