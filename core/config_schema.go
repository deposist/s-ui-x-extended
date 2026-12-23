package core

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"sync"

	"github.com/deposist/s-ui-x-extended/core/capabilities"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/schema"
	"github.com/sagernet/sing/service"
)

// Some registries keep an option decoder even when their constructor only
// reports a missing build tag. Keep those decoders for database upgrades,
// but never advertise their options in the live editor.
type schemaRegistry struct {
	option.ServiceOptionsRegistry
	unavailable map[string]bool
}

func (r schemaRegistry) OptionTypes() []string {
	types := slices.Clone(r.ServiceOptionsRegistry.OptionTypes())
	return slices.DeleteFunc(types, func(name string) bool { return r.unavailable[name] })
}

func schemaContext() context.Context {
	ctx := registryContext(context.Background())
	view := capabilities.BuildAPIView()
	inbounds, outbounds, endpoints, services := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, row := range view.Inbounds {
		inbounds[row.Type] = !row.Available
	}
	for _, row := range view.Outbounds {
		outbounds[row.Type] = !row.Available
	}
	for _, row := range view.Endpoints {
		endpoints[row.Type] = !row.Available
	}
	for _, row := range view.Services {
		services[row.Type] = !row.Available
	}
	tags := view.BuildTags
	dns := map[string]bool{
		"dhcp": !tags["with_dhcp"], "h3": !tags["with_quic"], "quic": !tags["with_quic"],
		"openconnect": !tags["with_openconnect"], "openvpn": !tags["with_openvpn"],
		"tailscale": !tags["with_tailscale"],
	}
	certificates := map[string]bool{"acme": !tags["with_acme"], "tailscale": !tags["with_tailscale"]}
	ctx = service.ContextWith[option.InboundOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.InboundOptionsRegistry](ctx), inbounds})
	ctx = service.ContextWith[option.OutboundOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.OutboundOptionsRegistry](ctx), outbounds})
	ctx = service.ContextWith[option.EndpointOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.EndpointOptionsRegistry](ctx), endpoints})
	ctx = service.ContextWith[option.ServiceOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.ServiceOptionsRegistry](ctx), services})
	ctx = service.ContextWith[option.DNSTransportOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.DNSTransportOptionsRegistry](ctx), dns})
	return service.ContextWith[option.CertificateProviderOptionsRegistry](ctx, schemaRegistry{service.FromContext[option.CertificateProviderOptionsRegistry](ctx), certificates})
}

// ConfigSchema describes the options registered by this binary. It contains
// types and constraints only, never values from the running configuration.
var ConfigSchema = sync.OnceValues(func() (json.RawMessage, error) {
	document, err := schema.Generate(schemaContext(), reflect.TypeFor[panelOptions]())
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(document, &root); err != nil {
		return nil, err
	}
	// These compatibility fields are decoded but never read by their
	// constructors. In particular, OpenVPN has its own working reconnect_delay.
	omitUnusedOptions(root, "Endpoint", "vpn-client", "pool_size", "reconnect_delay", "reject_delay")
	omitUnusedOptions(root, "Endpoint", "vpn-server", "pool_size")
	omitUnusedOptions(root, "Service", "manager", "inbounds")
	// Memory protection is a service. The DNS cache now manages its own expiry.
	omitUnusedOptions(root, "DebugOptions", "", "oom_killer")
	omitUnusedOptions(root, "CacheFileOptions", "", "rdrc_timeout")
	// All three QUIC controllers compute their own congestion window.
	for _, pair := range [][2]string{{"Inbound", "trusttunnel"}, {"Outbound", "trusttunnel"}, {"Outbound", "masque"}} {
		omitUnusedOptions(root, pair[0], pair[1], "cwnd")
	}
	return json.Marshal(root)
})

func omitUnusedOptions(root map[string]any, category, kind string, names ...string) {
	defs, _ := root["$defs"].(map[string]any)
	registry, _ := defs[category].(map[string]any)
	variants, _ := registry["oneOf"].([]any)
	if kind == "" {
		variants = []any{registry}
	}
	for _, item := range variants {
		variant, _ := item.(map[string]any)
		properties, _ := variant["properties"].(map[string]any)
		discriminator, _ := properties["type"].(map[string]any)
		if kind != "" && discriminator["const"] != kind {
			continue
		}
		for _, name := range names {
			delete(properties, name)
		}
	}
}
