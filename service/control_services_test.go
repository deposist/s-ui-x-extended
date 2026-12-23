package service

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/deposist/s-ui-x-extended/core"
	"github.com/deposist/s-ui-x-extended/core/capabilities"
	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
	CM "github.com/sagernet/sing-box/service/manager/constant"
)

func TestControlServicesValidateLinksAndPreserveClientTLS(t *testing.T) {
	initSettingTestDB(t)
	panel := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
	save := func(action, body string) error {
		_, err := panel.Save("services", action, json.RawMessage(body), "", "admin", "")
		return err
	}
	const client = `{"tag":"remote","type":"node-manager-api","api_type":"client","api_key":"test-only","server":"localhost","server_port":8443,"tls":{"enabled":true,"server_name":"node.example.org","min_version":"1.3"}}`
	for _, body := range []string{
		`{"tag":"a","type":"node-manager-api","api_type":"server","manager":"missing","api_key":"test-only"}`,
		`{"tag":"a","type":"manager-api","api_type":"client","protocol_type":"http","server":"localhost","server_port":1234}`,
		`{"tag":"a","type":"manager-api","api_type":"client","protocol_type":"ftp","server":"localhost","server_port":1234,"api_key":"test-only"}`,
		`{"tag":"a","type":"node","manager":"remote","uuid":"test-id"}`,
		`{"tag":"a","type":"node-manager-api","api_type":"client","api_key":"test-only","server":"localhost","server_port":8443,"tls_id":1}`,
		`{"tag":"a","type":"api","tls_id":91000}`,
	} {
		if err := save("new", body); err == nil {
			t.Fatalf("accepted invalid service %s", body)
		}
	}
	if err := save("new", client); err != nil {
		t.Fatal(err)
	}
	if err := save("new", `{"type":"node","tag":"a","uuid":"test-id","manager":"remote","inbounds":["missing"]}`); err == nil {
		t.Fatal("accepted unknown inbound")
	}
	if err := save("new", `{"type":"node","tag":"a","uuid":"test-id","manager":"remote","connection_limiters":["missing"]}`); err == nil {
		t.Fatal("accepted unknown limiter")
	}
	if err := save("new", `{"type":"node","tag":"a","uuid":"test-id","manager":"remote"}`); err != nil {
		t.Fatal(err)
	}
	if err := save("del", `"remote"`); err == nil {
		t.Fatal("deleted a client referenced by a node")
	}
	var item model.Service
	if err := database.GetDB().Where("tag = ?", "remote").First(&item).Error; err != nil {
		t.Fatal(err)
	}
	raw, err := panel.GetConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if err := core.ParseConfig(*raw); err != nil {
		t.Fatal(err)
	}
	services := decodedConfigArray(t, *raw, "services")
	if len(services) != 2 || services[0]["tls"].(map[string]any)["server_name"] != "node.example.org" {
		t.Fatal("client TLS settings missing after save")
	}
	if err := save("del", `"a"`); err != nil {
		t.Fatal(err)
	}
	if err := save("del", `"remote"`); err != nil {
		t.Fatal(err)
	}
}

func TestManagerAPIServiceTraffic(t *testing.T) {
	if !capabilities.BuildTags()["with_manager"] {
		t.Skip("requires a local manager")
	}
	for _, protocol := range []string{"http", "grpc"} {
		t.Run(protocol, func(t *testing.T) {
			initSettingTestDB(t)
			panel := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
			listener, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			port := listener.Addr().(*net.TCPAddr).Port
			key := rand.Text()
			for _, data := range []map[string]any{
				{"type": "manager", "tag": "local", "database": map[string]string{"driver": "sqlite", "dsn": filepath.Join(t.TempDir(), "controller.db")}},
				{"type": "manager-api", "tag": "control", "api_type": "server", "protocol_type": protocol, "manager": "local", "api_key": key, "listen": "127.0.0.1", "listen_port": port},
			} {
				body, err := json.Marshal(data)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := panel.Save("services", "new", body, "", "admin", ""); err != nil {
					t.Fatal(err)
				}
			}
			config, err := panel.GetConfig("")
			if err != nil {
				t.Fatal(err)
			}
			if err := listener.Close(); err != nil {
				t.Fatal(err)
			}
			server := core.NewCore()
			if err := server.Start(*config); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := server.Stop(); err != nil {
					t.Errorf("stop server: %v", err)
				}
			}()
			if protocol == "http" {
				httpClient := &http.Client{Timeout: 3 * time.Second}
				resp, err := httpClient.Get(fmt.Sprintf("http://127.0.0.1:%d/manager/v1/version", port))
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				if resp.StatusCode != http.StatusUnauthorized {
					t.Fatalf("missing key: status %d", resp.StatusCode)
				}
			}
			client := core.NewCore()
			clientConfig := fmt.Sprintf(`{"log":{"disabled":true},"services":[{"type":"manager-api","tag":"remote","protocol_type":%q,"api_type":"client","api_key":%q,"server":"127.0.0.1","server_port":%d}]}`, protocol, key, port)
			if err := client.Start([]byte(clientConfig)); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := client.Stop(); err != nil {
					t.Errorf("stop client: %v", err)
				}
			}()
			if err := client.WithFleetManager(func(manager CM.Manager) error {
				_, err := manager.GetNodes(map[string][]string{})
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
