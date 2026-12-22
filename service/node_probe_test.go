package service

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"testing"
	"time"

	"github.com/deposist/s-ui-x-extended/core"
	"github.com/deposist/s-ui-x-extended/database/model"
)

func TestNodeProbeChecksHTTPSViaScopedVLESS(t *testing.T) {
	db := initNodeTestDB(t)
	slaveCore := core.NewCore()
	t.Cleanup(func() { _ = slaveCore.Stop() })
	nodes := &NodeService{Runtime: NewRuntime(slaveCore)}
	panel := model.NodePanel{ID: 1, UUID: "test-slave", Role: "slave", PublicHost: "127.0.0.1"}
	if err := db.Create(&panel).Error; err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	inbound := model.Inbound{Type: "vless", Tag: "public", OutJson: json.RawMessage(`{}`), Addrs: json.RawMessage(`[]`),
		Options: json.RawMessage(fmt.Sprintf(`{"listen":"127.0.0.1","listen_port":%d}`, port))}
	if err := db.Create(&inbound).Error; err != nil {
		t.Fatal(err)
	}
	if err := slaveCore.Start([]byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	state := PeerSyncResponse{Users: []peerUser{}}
	bindLocalPeerInventory(t, nodes, panel, &state)
	// Release the reservation just before the inbound binds, then start the HTTPS target.
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := nodes.applyPeerState(panel, state); err != nil {
		t.Fatal(err)
	}
	instance := slaveCore.GetInstance()

	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	control, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	dest := netip.MustParseAddrPort(control.Host)
	roots := x509.NewCertPool()
	roots.AddCert(target.Certificate())
	peer := PeerInbound{ID: inbound.Id, Tag: inbound.Tag, Type: inbound.Type, Link: publicPeerLink(inbound)}
	access, err := newPeerProbeAccess(peer, dest, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	state.Probe = &access
	if err := nodes.applyPeerState(panel, state); err != nil {
		t.Fatal(err)
	}
	if slaveCore.GetInstance() != instance {
		t.Fatal("starting a probe restarted the entire Slave proxy")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	if stage, result, _ := runPeerHTTPSProbe(ctx, peer, "127.0.0.1", netip.MustParseAddr("127.0.0.1"), control, dest, access, roots); stage != "https" || result != "success" {
		t.Fatalf("HTTPS check through authorized inbound failed: %s/%s", stage, result)
	}
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer other.Close()
	otherURL, err := url.Parse(other.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, result, _ := runPeerHTTPSProbe(ctx, peer, "127.0.0.1", netip.MustParseAddr("127.0.0.1"), otherURL, netip.MustParseAddrPort(otherURL.Host), access, roots); result == "success" {
		t.Fatal("probe credential could reach a different destination")
	}
	state.Probe = nil
	if err := nodes.applyPeerState(panel, state); err != nil {
		t.Fatal(err)
	}
	if slaveCore.GetInstance() != instance {
		t.Fatal("removing a probe restarted the entire Slave proxy")
	}
	if _, result, _ := runPeerHTTPSProbe(ctx, peer, "127.0.0.1", netip.MustParseAddr("127.0.0.1"), control, dest, access, roots); result == "success" {
		t.Fatal("probe credential stayed active after cleanup")
	}
}

func TestPeerCheckCooldownAppliesOnlyToCurrentAddress(t *testing.T) {
	db := initNodeTestDB(t)
	s := &NodeService{Runtime: NewRuntime(nil)}
	if err := s.SetMaster(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUI_NODE_PROBE_URL", "https://127.0.0.1/")
	t.Setenv("SUI_NODE_PROBE_CA_FILE", "")
	t.Setenv("SUI_NODE_PROBE_LOOPBACK", "")
	inventory, err := json.Marshal(NodeInventory{Inbounds: []NodeInventoryInbound{{
		ID: 17, Type: "vless", Tag: "test", PeerLink: &peerPublicLink{Port: 443},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	node := model.Node{UUID: "probe-node", Name: "test", LinkHost: "127.0.0.1", Inventory: inventory, Enabled: true, EnrollmentDigest: "paired", PeerLeaseCapable: true}
	if err := db.Create(&node).Error; err != nil {
		t.Fatal(err)
	}
	key := peerProbeKey{nodeUUID: node.UUID, inboundID: 17}
	recent := PeerProbeResult{InboundID: 17, Stage: "https", Result: "success", CheckedAt: time.Now().Unix()}
	s.runtime().nodeProbes.jobs = map[peerProbeKey]*peerProbeJob{
		key: {db: db, inventoryDigest: peerInventoryDigest(inventory, node.LinkHost), result: recent},
	}
	if got, err := s.StartPeerProbe(node.UUID, 17); err != nil || got != recent {
		t.Fatalf("expected the recent check on the same address: %+v %v", got, err)
	}
	if err := db.Model(&node).Update("link_host", "127.0.0.2").Error; err != nil {
		t.Fatal(err)
	}
	if got, err := s.StartPeerProbe(node.UUID, 17); err != nil || got.Result != "running" {
		t.Fatalf("new address reused a previous result: %+v %v", got, err)
	}
	// Loopback is ineligible here, so the worker must finish without dialing.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var count int64
		if err := db.Model(&model.PeerProbeSnapshot{}).Where("node_uuid = ? AND result = ?", node.UUID, "address_rejected").Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("missing result for changed address")
}
