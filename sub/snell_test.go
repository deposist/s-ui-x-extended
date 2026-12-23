package sub

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/deposist/s-ui-x-extended/core"
	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/service"
	"github.com/sagernet/sing/common/metadata"
)

func TestSnellSubscriptionTraffic(t *testing.T) {
	for _, version := range []int{5, 6} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			initSubTestDB(t)
			db := database.GetDB()
			panel := service.NewConfigServiceWithRuntime(service.NewRuntimeWithCoreProvider(nil))
			listener, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			psk, key := rand.Text(), rand.Text()
			in := map[string]any{"type": "snell", "tag": "test-in", "listen": "127.0.0.1", "listen_port": listener.Addr().(*net.TCPAddr).Port, "version": version, "psk": psk}
			if version == 5 {
				in["obfs_mode"] = "http"
			} else {
				in["mode"] = "default"
			}
			raw, err := json.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = panel.Save("inbounds", "new", raw, "", "admin", "127.0.0.1"); err != nil {
				t.Fatal(err)
			}
			var row model.Inbound
			if err := db.Where("tag = ?", "test-in").First(&row).Error; err != nil {
				t.Fatal(err)
			}
			ids, err := json.Marshal([]uint{row.Id})
			if err != nil {
				t.Fatal(err)
			}
			credentials, err := json.Marshal(map[string]any{"snell": map[string]string{"name": "snell-user", "userkey": key}})
			if err != nil {
				t.Fatal(err)
			}
			client := model.Client{Enable: true, Name: "snell-user", Config: credentials, Inbounds: ids}
			if err := db.Create(&client).Error; err != nil {
				t.Fatal(err)
			}
			outbounds, _, err := (&JsonService{}).getOutbounds(client.Config, []*model.Inbound{&row})
			if err != nil || len(*outbounds) != 1 {
				t.Fatalf("Snell subscription: %v", err)
			}
			out := (*outbounds)[0]
			if out["userkey"] != key || out["psk"] != psk || out["name"] != nil || out["users"] != nil {
				t.Fatal("subscription did not isolate the requesting client's key")
			}
			out["tag"] = "test-client"
			server := core.NewCore()
			defer func() {
				if err := server.Stop(); err != nil {
					t.Errorf("stop server: %v", err)
				}
			}()
			start := func() {
				t.Helper()
				conf, err := panel.GetConfig(`{"log":{"disabled":true}}`)
				if err != nil {
					t.Fatal(err)
				}
				if err := server.Start(*conf); err != nil {
					t.Fatal(err)
				}
			}
			if err := listener.Close(); err != nil {
				t.Fatal(err)
			}
			start()
			endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			defer endpoint.Close()
			destination := metadata.ParseSocksaddr(endpoint.Listener.Addr().String())
			request := func() error {
				t.Helper()
				cfg, err := json.Marshal(map[string]any{"outbounds": []any{out}, "log": map[string]bool{"disabled": true}})
				if err != nil {
					t.Fatal(err)
				}
				peer := core.NewCore()
				if err := peer.Start(cfg); err != nil {
					t.Fatal(err)
				}
				defer func() {
					if err := peer.Stop(); err != nil {
						t.Errorf("stop peer: %v", err)
					}
				}()
				ob, ok := peer.OutboundManager().Outbound("test-client")
				if !ok {
					t.Fatal("subscription is missing from the client core")
				}
				transport := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
					return ob.DialContext(ctx, network, destination)
				}}
				defer transport.CloseIdleConnections()
				resp, err := (&http.Client{Transport: transport, Timeout: 3 * time.Second}).Get(endpoint.URL)
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusNoContent {
					return fmt.Errorf("HTTP status %d", resp.StatusCode)
				}
				return nil
			}
			if err := request(); err != nil {
				t.Fatalf("Snell v%d subscription traffic: %v", version, err)
			}
			if err := server.Stop(); err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&client).Update("enable", false).Error; err != nil {
				t.Fatal(err)
			}
			start()
			delete(out, "userkey")
			if err := request(); err == nil {
				t.Fatal("disabled client accessed a managed Snell listener with its old PSK")
			}
		})
	}
}
