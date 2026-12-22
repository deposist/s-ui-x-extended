package core

import (
	"context"
	"fmt"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	localProvider "github.com/sagernet/sing-box/provider/local"
)

// Inline lists have already loaded their outbounds during construction.
// Starting the file watcher would try to read a nonexistent, empty path.
type inlineProvider struct {
	*localProvider.ProviderLocal
}

func newInlineProvider(ctx context.Context, router adapter.Router, factory log.Factory, tag string, opts option.ProviderInlineOptions) (adapter.Provider, error) {
	base, err := localProvider.NewProviderInline(ctx, router, factory, tag, opts)
	if err != nil {
		return nil, err
	}
	local, ok := base.(*localProvider.ProviderLocal)
	if !ok {
		return base, nil
	}
	if len(local.Outbounds()) != len(opts.Outbounds) {
		_ = local.Close()
		return nil, fmt.Errorf("inline provider %q could not create all of its outbounds", tag)
	}
	return &inlineProvider{local}, nil
}

func (p *inlineProvider) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	scope.Add(p.Close)
	p.UpdateGroups()
	return p.Adapter.Start()
}
