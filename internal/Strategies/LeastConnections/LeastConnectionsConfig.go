package LeastConnections

import (
	"GoLoadBalancer/internal/backendConfig"
	"sync/atomic"
)

type LeastConnectionsConfig struct {
	backends []backendConfig.BackendConfig
	health   []atomic.Bool
}

func (lc *LeastConnectionsConfig) GetBackends() *[]backendConfig.BackendConfig {
	return &lc.backends
}

func (lc *LeastConnectionsConfig) GetHealths() *[]atomic.Bool {
	return &lc.health
}

func NewLeastConnectionsConfig(backends []backendConfig.BackendConfig) *LeastConnectionsConfig {
	var newLeastConnectionsConfig LeastConnectionsConfig

	var newHealth []atomic.Bool
	var newBackends []backendConfig.BackendConfig
	for _, backend := range backends {
		if backend.Enabled {
			newBackends = append(newBackends, backend)

			var healthy atomic.Bool
			healthy.Store(true)
			newHealth = append(newHealth, healthy)
		}
	}

	newLeastConnectionsConfig.SetBackends(newBackends)
	newLeastConnectionsConfig.SetHealth(newHealth)

	return &newLeastConnectionsConfig
}

func (ll *LeastConnectionsConfig) GetUrl(index int) string {
	return ll.backends[index].Url
}

func (ll *LeastConnectionsConfig) GetHealth(index int) bool {
	return ll.health[index].Load()
}

func (ll *LeastConnectionsConfig) SetHealthByIndex(index int, health bool) {
	ll.health[index].Store(health)
}

func (ll *LeastConnectionsConfig) SetHealth(healths []atomic.Bool) {
	ll.health = healths
}

func (ll *LeastConnectionsConfig) SetBackends(backends []backendConfig.BackendConfig) {
	ll.backends = backends
}

func (ll *LeastConnectionsConfig) GetBackendsLength() int {
	return len(ll.backends)
}
