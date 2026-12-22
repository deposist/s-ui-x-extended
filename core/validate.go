package core

import (
	"context"

	sb "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/option"
)

// registryContext returns a context carrying every registry sing-box needs to
// decode a config: without it the discriminated unions for inbounds,
// outbounds, endpoints, providers, DNS transports and services cannot resolve
// their concrete option types.
//
// This is the single definition shared by ValidateConfig and the
// rule-condition helpers, so a condition-only check decodes rules exactly the
// way a full validation does.
func registryContext(ctx context.Context) context.Context {
	return sb.Context(ctx, InboundRegistry(), OutboundRegistry(), EndpointRegistry(), ProviderRegistry(), DNSTransportRegistry(), ServiceRegistry(), CertificateProviderRegistry())
}

// ValidateInboundJSON performs the exact strict inbound parse used by AddInbound.
// It is parse-only: it does not construct adapters, bind listeners, access the
// live core, or mutate the database.
func ValidateInboundJSON(config []byte) error {
	var inbound option.Inbound
	return inbound.UnmarshalJSONContext(registryContext(context.Background()), config)
}

// ValidateServiceJSON uses the same registry as the running panel without
// starting the service or opening a listener.
func ValidateServiceJSON(config []byte) error {
	var srv option.Service
	return srv.UnmarshalJSONContext(registryContext(context.Background()), config)
}

func ValidateOutboundJSON(config []byte) error {
	var outbound option.Outbound
	return outbound.UnmarshalJSONContext(registryContext(context.Background()), config)
}

func ValidateEndpointJSON(config []byte) error {
	var endpoint option.Endpoint
	return endpoint.UnmarshalJSONContext(registryContext(context.Background()), config)
}

func ValidateProviderJSON(config []byte) error {
	var provider option.Provider
	return provider.UnmarshalJSONContext(registryContext(context.Background()), config)
}

// ParseConfig checks nested options and duplicate tags without constructing
// adapters. It is safe inside a save transaction.
func ParseConfig(config []byte) error {
	var opt option.Options
	return opt.UnmarshalJSONContext(registryContext(context.Background()), config)
}

// ValidateConfig builds a sing-box instance from the supplied config without
// starting its lifecycle. It catches parse and construction failures while
// avoiding listener binds, outbound dials, and cache/ruleset downloads.
func ValidateConfig(sbConfig []byte) error {
	var opt option.Options
	ctx := registryContext(context.Background())
	if err := opt.UnmarshalJSONContext(ctx, sbConfig); err != nil {
		return err
	}
	instance, err := NewBox(Options{
		Context: ctx,
		Options: opt,
	})
	if err != nil {
		return err
	}
	return instance.Close()
}
