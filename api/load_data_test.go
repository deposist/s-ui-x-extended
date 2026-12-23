package api

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/deposist/s-ui-x-extended/core"
	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/service"

	"github.com/gin-gonic/gin"
)

func TestLoadDataIncludesSubscriptionURIOverrides(t *testing.T) {
	settingService := initSessionTestDB(t)
	restoreRuntime := service.ReplaceDefaultRuntimeForTest(service.NewRuntime(core.NewCore()))
	t.Cleanup(restoreRuntime)
	if _, err := settingService.GetAllSetting(); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"subJsonURI":  "https://json.example/sub/",
		"subClashURI": "https://clash.example/sub/",
	} {
		if err := database.GetDB().Model(model.Setting{}).Where("key = ?", key).Update("value", value).Error; err != nil {
			t.Fatal(err)
		}
	}

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "http://panel.example/api/load", nil)

	data, err := (&ApiService{}).getData(c)
	if err != nil {
		t.Fatal(err)
	}
	payload, ok := data.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected load payload: %#v", data)
	}
	if payload["subJsonURI"] != "https://json.example/sub/" {
		t.Fatalf("subJsonURI override missing: %#v", payload)
	}
	if payload["subClashURI"] != "https://clash.example/sub/" {
		t.Fatalf("subClashURI override missing: %#v", payload)
	}
}

func TestLoadDataReturnsAuthoritativeRevisionForFullAndUnchangedResponses(t *testing.T) {
	initSessionTestDB(t)
	runtime := service.NewRuntime(core.NewCore())
	restoreRuntime := service.ReplaceDefaultRuntimeForTest(runtime)
	t.Cleanup(restoreRuntime)
	apiService := NewApiService(WithRuntime(runtime))

	gin.SetMode(gin.TestMode)
	load := func(rawURL string) map[string]interface{} {
		t.Helper()
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, rawURL, nil)
		data, err := apiService.getData(c)
		if err != nil {
			t.Fatal(err)
		}
		payload, ok := data.(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected load payload: %#v", data)
		}
		return payload
	}

	if err := apiService.ProviderService.Save(database.GetDB(), "new", []byte(`{"tag":"office","type":"inline","outbounds":[{"type":"direct","tag":"local-office"}]}`)); err != nil {
		t.Fatal(err)
	}
	full := load("http://panel.example/api/load")
	providers, ok := full["providers"].(*[]map[string]any)
	if !ok || providers == nil || len(*providers) != 1 || (*providers)[0]["tag"] != "office" {
		t.Fatalf("expected the saved provider on a full page load, got %#v", full["providers"])
	}
	revision, ok := full["revision"].(int64)
	if !ok || revision <= 0 {
		t.Fatalf("expected positive authoritative revision, got %#v", full["revision"])
	}
	if _, ok := full["config"]; !ok {
		t.Fatalf("expected initial full snapshot, got %#v", full)
	}

	unchanged := load("http://panel.example/api/load?lu=" + strconv.FormatInt(revision, 10))
	if unchanged["revision"] != revision {
		t.Fatalf("revision changed without a server update: got %#v want %d", unchanged["revision"], revision)
	}
	if _, ok := unchanged["providers"]; ok {
		t.Fatal("unchanged response unexpectedly included providers")
	}
	if _, ok := unchanged["config"]; ok {
		t.Fatalf("unchanged response unexpectedly included config: %#v", unchanged)
	}

	client := model.Client{Enable: true, Name: "revision", Inbounds: []byte("[]"), SubSecret: "old"}
	if err := database.GetDB().Create(&client).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := apiService.ClientService.RotateSubSecret(strconv.FormatUint(uint64(client.Id), 10)); err != nil {
			t.Fatal(err)
		}
		changed := load("http://panel.example/api/load?lu=" + strconv.FormatInt(revision, 10))
		next, ok := changed["revision"].(int64)
		if !ok || next <= revision || changed["config"] == nil {
			t.Fatalf("client update missed: revision %d -> %d", revision, next)
		}
		revision = next
	}
}
