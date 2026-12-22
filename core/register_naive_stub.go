//go:build !with_naive_outbound

package core

import "github.com/sagernet/sing-box/adapter/outbound"

func registerNaiveOutbound(*outbound.Registry) {}
