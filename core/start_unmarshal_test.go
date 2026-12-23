package core

import (
	"strings"
	"testing"
)

// TestStartReturnsErrorOnMalformedConfig pins the M7 fix: Core.Start must
// surface a config-unmarshal failure instead of swallowing it. Before the fix,
// Start only logged the error and fell through to NewBox+Start on an empty
// option set (which succeeds because nothing listens), returning nil — so the
// caller marked the core "running" while no inbound was actually serving.
func TestStartReturnsErrorOnMalformedConfig(t *testing.T) {
	c := NewCore()

	err := c.Start([]byte("{ this is not valid sing-box json"))
	if err == nil {
		t.Fatal("Start must return an error when the config cannot be unmarshaled")
	}
	if c.IsRunning() {
		t.Fatal("core must not report running after a failed config parse")
	}
	if c.GetInstance() != nil {
		t.Fatal("core must not retain a box instance after a failed config parse")
	}
}

func TestStartRejectsMissingRoutingTargets(t *testing.T) {
	for _, tt := range []struct{ name, config, want string }{
		{"default outbound", `{"route":{"final":"absent"}}`, "default outbound not found: absent"},
		{"missing explicit direct", `{"outbounds":[{"type":"direct","tag":"other"}],"route":{"final":"direct"}}`, "default outbound not found: direct"},
		{"default DNS server", `{"dns":{"final":"absent"}}`, "default DNS server not found: absent"},
		{"route rule", `{"route":{"rules":[{"network":"tcp","action":"route","outbound":"absent"}]}}`, "outbound not found: absent"},
		{"resolve rule", `{"route":{"rules":[{"network":"tcp","action":"resolve","server":"absent"}]}}`, "DNS server not found: absent"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCore()
			err := c.Start([]byte(tt.config))
			if err == nil {
				if stopErr := c.Stop(); stopErr != nil {
					t.Errorf("stop unexpected instance: %v", stopErr)
				}
				t.Fatal("started with a missing target")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
			if c.IsRunning() || c.GetInstance() != nil {
				t.Fatal("failed start left a running instance")
			}
		})
	}
}

func TestStartUsesLegacyImplicitDirectExit(t *testing.T) {
	c := NewCore()
	if err := c.Start([]byte(`{"route":{"final":"direct","rules":[{"network":"tcp","action":"route","outbound":"direct"}]}}`)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := c.Stop(); err != nil {
			t.Error(err)
		}
	}()
	if exit := c.OutboundManager().Default(); exit == nil || exit.Tag() != "direct" || exit.Type() != "direct" {
		t.Fatalf("missing implicit direct exit: %v", exit)
	}
}
