package core

import (
	"errors"
	"fmt"

	CM "github.com/sagernet/sing-box/service/manager/constant"
)

// ErrFleetUnavailable is returned when the running core has no manager service,
// either because the build lacks -tags with_manager, because the controller role
// is not configured, or because the core is between restarts.
var ErrFleetUnavailable = errors.New("fleet manager is not available")

// WithFleetManager runs fn against the manager service of the running core.
//
// The manager pointer must never escape: a concurrent core restart destroys it,
// so every call re-resolves it under withRuntime's read lock, which also keeps
// the runtime stable for the whole callback. Callers must not cache the
// *manager.Service they receive.
func (c *Core) WithFleetManager(fn func(manager CM.Manager) error) error {
	return c.withRuntime(func(rt coreRuntime) error {
		if rt.serviceManager == nil {
			return ErrFleetUnavailable
		}
		// A locally managed fleet can coexist with API clients used by
		// other services. Never fan a single user edit out to all of them.
		var local, remote CM.Manager
		var localCount, remoteCount int
		for _, service := range rt.serviceManager.Services() {
			manager, ok := service.(CM.Manager)
			if !ok {
				continue
			}
			if service.Type() == "manager" {
				if service.Tag() == "fleet" {
					return fn(manager)
				}
				local, localCount = manager, localCount+1
			} else {
				remote, remoteCount = manager, remoteCount+1
			}
		}
		switch {
		case localCount == 1:
			return fn(local)
		case localCount > 1:
			return fmt.Errorf("%w: multiple local managers, name the intended controller fleet", ErrFleetUnavailable)
		case remoteCount == 1:
			return fn(remote)
		case remoteCount > 1:
			return fmt.Errorf("%w: multiple manager clients and no local controller", ErrFleetUnavailable)
		default:
			return fmt.Errorf("%w: no manager service is running", ErrFleetUnavailable)
		}
	})
}
