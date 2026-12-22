package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/deposist/s-ui-x-extended/service"
)

func TestManualNodeKeepsDisabledStateAndCanClearAddress(t *testing.T) {
	router, cookies := nodeTestRouter(t)
	save := func(method, path string, fields url.Values) service.NodeView {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(fields.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := performAuthenticatedTestRequest(router, req, cookies...)
		var result struct {
			Success bool             `json:"success"`
			Node    service.NodeView `json:"obj"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || !result.Success {
			t.Fatalf("%s: save failed: %v, %s", method, err, response.Body)
		}
		return result.Node
	}
	node := save(http.MethodPost, "/api/nodes", url.Values{
		"name": {"Test"}, "linkHost": {"edge.example.org"}, "enabled": {"false"},
	})
	if node.Enabled {
		t.Error("node created enabled despite explicit false")
	}
	path := "/api/nodes/" + node.UUID
	renamed := save(http.MethodPatch, path, url.Values{"name": {"Renamed"}})
	if renamed.Enabled || renamed.LinkHost != "edge.example.org" || renamed.Name != "Renamed" {
		t.Errorf("patch did not preserve omitted fields: %+v", renamed)
	}
	changed := save(http.MethodPatch, path+"?linkHost=other.example.org", nil)
	if changed.LinkHost != "other.example.org" {
		t.Errorf("address in query was ignored: %q", changed.LinkHost)
	}
	cleared := save(http.MethodPatch, path, url.Values{"linkHost": {""}, "enabled": {"true"}})
	if !cleared.Enabled || cleared.LinkHost != "" {
		t.Errorf("could not clear the published address: %+v", cleared)
	}
}
