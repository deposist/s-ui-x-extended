package sub

import (
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/service"
)

func newFormatRouter(t *testing.T, settings map[string]string) http.Handler {
	t.Helper()
	initSubTestDB(t)
	resetRateLimitBucketsForTest()
	ClearSubscriptionOutputCache()
	t.Cleanup(ClearSubscriptionOutputCache)
	if _, err := (&service.SettingService{}).GetAllSetting(); err != nil {
		t.Fatal(err)
	}
	setSubSetting(t, "subEncode", "false")
	for key, value := range settings {
		setSubSetting(t, key, value)
	}
	client := model.Client{
		Enable: true, Name: "test-client", SubSecret: "test-id",
		Inbounds: []byte("[]"), Config: []byte("{}"), Links: []byte(goldenSubLinks),
	}
	if err := database.GetDB().Create(&client).Error; err != nil {
		t.Fatal(err)
	}
	server := NewServer()
	router, err := server.initRouter()
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func TestSubscriptionFormatNegotiation(t *testing.T) {
	router := newFormatRouter(t, map[string]string{"subJsonPath": "/custom-json/", "subClashPath": "/custom-clash/"})
	const base = "/sub/test-id"
	for _, tc := range []struct {
		path, accept, agent, wantType string
	}{
		{base, "", "", "text/plain"},
		{base, "*/*", "browser", "text/plain"},
		{base, "text/html, application/xhtml+xml, */*;q=0.8", "", "text/plain"},
		{base, "application/json", "", "application/json"},
		{base, "Application/JSON; charset=utf-8", "Clash", "application/json"},
		{base, "application/yaml", "", "application/yaml"},
		{base, "text/yaml", "", "application/yaml"},
		{base, "*/*", "Clash.Meta/1.0", "application/yaml"},
		{base, "", "clash-verge", "application/yaml"},
		{base, "", "my-clash-client", "text/plain"},
		{base, "application/json;q=0.4, text/yaml;q=0.9", "", "application/yaml"},
		{base, "text/plain, application/json;q=0.7", "Clash", "text/plain"},
		{base, "application/json;q=0, */*", "", "text/plain"},
		{base, "application/yaml;q=0", "Clash", "text/plain"},
		{base, "application/json;q=invalid, text/yaml", "", "application/yaml"},
		{base + "?format=clash", "application/json", "", "application/yaml"},
		{base + "?format=json", "application/yaml", "Clash", "application/json"},
		{"/json/test-id?format=clash", "application/yaml", "Clash", "application/json"},
		{"/sub/json/test-id", "text/yaml", "", "application/json"},
		{"/custom-json/test-id", "application/yaml", "", "application/json"},
		{"/clash/test-id", "application/json", "", "application/yaml"},
		{"/sub/clash/test-id", "application/json", "", "application/yaml"},
		{"/custom-clash/test-id", "application/json", "", "application/yaml"},
	} {
		t.Run(tc.path+" "+tc.accept+" "+tc.agent, func(t *testing.T) {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				req := httptest.NewRequest(method, tc.path, nil)
				req.Header.Set("Accept", tc.accept)
				req.Header.Set("User-Agent", tc.agent)
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("%s: status %d", method, rec.Code)
				}
				mediaType, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type"))
				if err != nil || mediaType != tc.wantType {
					t.Fatalf("%s: got %q, want %q", method, mediaType, tc.wantType)
				}
				if rec.Header().Get("Subscription-Userinfo") == "" || rec.Header().Get("Cache-Control") != "no-store" {
					t.Fatalf("%s: missing subscription headers", method)
				}
				if tc.path == base {
					vary := strings.Join(rec.Header().Values("Vary"), ",")
					if !strings.Contains(vary, "Accept") || !strings.Contains(vary, "User-Agent") {
						t.Fatalf("%s: Vary = %q", method, vary)
					}
				}
				if method == http.MethodHead {
					if rec.Body.Len() != 0 {
						t.Fatal("HEAD rendered a body")
					}
					continue
				}
				switch tc.wantType {
				case "application/json":
					if !json.Valid(rec.Body.Bytes()) || !strings.Contains(rec.Body.String(), `"outbounds"`) {
						t.Fatal("expected a sing-box profile")
					}
				case "application/yaml":
					if !strings.Contains(rec.Body.String(), "proxy-groups:") {
						t.Fatal("expected a Clash profile")
					}
				default:
					if rec.Body.String() != goldenSubBody {
						t.Fatal("default links changed")
					}
				}
			}
		})
	}
}

func TestSubscriptionNegotiationWithGzipAndMultipleAcceptFields(t *testing.T) {
	router := newFormatRouter(t, map[string]string{"subPath": "/"})
	req := httptest.NewRequest(http.MethodGet, "/test-id", nil)
	req.Header.Add("Accept", "text/yaml;q=0.5")
	req.Header.Add("Accept", "application/json")
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	vary := strings.Join(rec.Header().Values("Vary"), ",")
	for _, token := range []string{"Accept-Encoding", "User-Agent", "Accept"} {
		if !strings.Contains(vary, token) {
			t.Errorf("missing %q in Vary %q", token, vary)
		}
	}
	reader, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil || !json.Valid(body) {
		t.Fatalf("expected gzip JSON: %v", err)
	}
}

func TestNegotiatedJSONPreservesDNSAndResolver(t *testing.T) {
	for _, prefix := range []string{"/sub/", "/profiles/mobile/"} {
		t.Run(prefix, func(t *testing.T) {
			router := newFormatRouter(t, map[string]string{
				"subPath":    prefix,
				"subJsonExt": `{"dns":{"servers":[{"type":"local","tag":"local-dns"}]},"default_domain_resolver":"local-dns"}`,
			})
			base := prefix + "test-id"
			var expected string
			for _, path := range []string{base + "?format=json", base, "/json/test-id", prefix + "json/test-id"} {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				if path == base {
					req.Header.Set("Accept", "application/json")
				}
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("%s: status %d", path, rec.Code)
				}
				if expected != "" {
					if rec.Body.String() != expected {
						t.Errorf("%s: different profile from ?format=json", path)
					}
					continue
				}
				expected = rec.Body.String()
				var profile struct {
					DNS struct {
						Servers []struct{ Tag string }
					}
					Route struct {
						Resolver string `json:"default_domain_resolver"`
					}
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &profile); err != nil {
					t.Fatal(err)
				}
				if len(profile.DNS.Servers) != 1 || profile.DNS.Servers[0].Tag != "local-dns" || profile.Route.Resolver != "local-dns" {
					t.Fatal("DNS server or default domain resolver missing from profile")
				}
			}
		})
	}
}

func TestSubscriptionFormatSettingsAndErrors(t *testing.T) {
	router := newFormatRouter(t, map[string]string{"subLinkEnable": "false"})
	const base = "/sub/test-id"
	check := func(path, accept string, status int) {
		t.Helper()
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, path, nil)
			req.Header.Set("Accept", accept)
			router.ServeHTTP(rec, req)
			if rec.Code != status {
				t.Errorf("%s %s %s: status %d, want %d", method, path, accept, rec.Code, status)
			}
			if method == http.MethodHead && rec.Body.Len() != 0 {
				t.Errorf("HEAD %s returned a body", path)
			}
			if status == http.StatusOK && method == http.MethodGet && !strings.Contains(rec.Body.String(), "example.org") {
				t.Errorf("%s %s: missing external connection when link delivery is off", path, accept)
			}
			if status != http.StatusOK && rec.Header().Get("Subscription-Userinfo") != "" {
				t.Errorf("unexpected client metadata on status %d", status)
			}
		}
	}
	check(base, "", http.StatusNotFound)
	check(base+"?format=unknown", "application/json", http.StatusBadRequest)
	check(base+"?format=", "application/yaml", http.StatusBadRequest)
	check("/json/unknown", "", http.StatusNotFound)
	check("/json/test-id", "", http.StatusOK)
	check(base+"?format=json", "", http.StatusOK)
	check(base, "application/json", http.StatusOK)
	check("/clash/test-id", "", http.StatusOK)
	check(base, "application/yaml", http.StatusOK)

	// A previously rendered profile must respect a later change to its own switch.
	setSubSetting(t, "subLinkEnable", "true")
	setSubSetting(t, "subJsonEnable", "false")
	check("/json/test-id", "", http.StatusNotFound)
	check(base, "application/json", http.StatusNotFound)
	check(base+"?format=clash", "", http.StatusOK)
	setSubSetting(t, "subClashEnable", "false")
	check("/clash/test-id", "", http.StatusNotFound)
	check(base, "text/yaml", http.StatusNotFound)
	check(base, "", http.StatusOK)
}

func TestSubscriptionRotationRevokesAllCachedFormats(t *testing.T) {
	router := newFormatRouter(t, nil)
	var client model.Client
	db := database.GetDB()
	if err := db.Where("name = ?", "test-client").First(&client).Error; err != nil {
		t.Fatal(err)
	}
	oldID := client.SubSecret
	checkSubscriptionStatus(t, router, oldID, http.StatusOK)
	if _, err := (&service.ClientService{}).RotateSubSecret(strconv.FormatUint(uint64(client.Id), 10)); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&client, client.Id).Error; err != nil {
		t.Fatal(err)
	}
	checkSubscriptionStatus(t, router, oldID, http.StatusNotFound)
	checkSubscriptionStatus(t, router, client.SubSecret, http.StatusOK)
}

func TestSubscriptionLegacyNameStopsWorkingWhenSecretRequired(t *testing.T) {
	router := newFormatRouter(t, map[string]string{"subSecretRequired": "false"})
	checkSubscriptionStatus(t, router, "test-client", http.StatusOK)
	setSubSetting(t, "subSecretRequired", "true")
	checkSubscriptionStatus(t, router, "test-client", http.StatusNotFound)
	checkSubscriptionStatus(t, router, "test-id", http.StatusOK)
}

func checkSubscriptionStatus(t *testing.T, router http.Handler, subID string, want int) {
	t.Helper()
	for _, prefix := range []string{"/sub/", "/json/", "/clash/"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, prefix+subID, nil))
		if rec.Code != want {
			t.Errorf("%s status = %d, want %d", prefix, rec.Code, want)
		}
	}
}

func TestSubscriptionSettingsSaveRefreshesCachedResponses(t *testing.T) {
	router := newFormatRouter(t, map[string]string{"subTitle": "before", "subRateLimitPerIP": "60"})
	get := func() *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sub/test-id", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status %d", rec.Code)
		}
		return rec
	}
	first := get()
	if first.Header().Get("Profile-Title") != "before" || first.Body.String() != goldenSubBody {
		t.Fatal("unexpected initial subscription")
	}
	settings := json.RawMessage(`{"subTitle":"after","subEncode":"true","subRateLimitPerIP":"120"}`)
	if _, err := (&service.ConfigService{}).Save("settings", "set", settings, "", "admin", "example.org"); err != nil {
		t.Fatal(err)
	}
	next := get()
	if next.Header().Get("Profile-Title") != "after" || next.Body.String() != base64.StdEncoding.EncodeToString([]byte(goldenSubBody)) {
		t.Error("changed title or encoding was not applied to the next response")
	}
	if got := currentRateLimitRequests(time.Now()); got != 120 {
		t.Errorf("cached request limit = %d, want 120", got)
	}
}
