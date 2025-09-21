package IpHash

import (
	"GoLoadBalancer/internal/backendConfig"
	"sync/atomic"
)

type IpHashConfig struct {
	backends []backendConfig.BackendConfig
	health   []atomic.Bool
}

func (ih *IpHashConfig) GetBackends() *[]backendConfig.BackendConfig {
	return &ih.backends
}

func (ih *IpHashConfig) GetHealths() *[]atomic.Bool {
	return &ih.health
}

func (ih *IpHashConfig) SetHealth(health []atomic.Bool) {
	ih.health = health
}

func (ih *IpHashConfig) SetHealthByIndex(index int, health bool) {
	ih.health[index].Store(health)
}

func (ih *IpHashConfig) GetHealthByIndex(index int) bool {
	return ih.health[index].Load()
}

func (ih *IpHashConfig) GetUrl(index int) string {
	return ih.backends[index].Url
}

func (ih *IpHashConfig) GetBackendsLength() int {
	return len(ih.backends)
}

func (ih *IpHashConfig) SetBackends(backends []backendConfig.BackendConfig) {
	ih.backends = backends
}

func NewIpHashConfig(backends []backendConfig.BackendConfig) *IpHashConfig {
	var newBackends []backendConfig.BackendConfig

	for _, backend := range backends {
		if backend.Enabled {
			newBackends = append(newBackends, backend)
		}
	}

	newHealth := make([]atomic.Bool, len(newBackends))

	for i := range newHealth {
		newHealth[i].Store(true)
	}

	return &IpHashConfig{newBackends, newHealth}
}
