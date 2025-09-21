package WeightedRoundRobin

import (
	"GoLoadBalancer/internal/backendConfig"
	"sync/atomic"
)

type WeightedRoundRobinConfig struct {
	backends []backendConfig.BackendConfig
	health   []atomic.Bool
}

func (rr *WeightedRoundRobinConfig) GetBackends() *[]backendConfig.BackendConfig {
	return &rr.backends
}

func (rr *WeightedRoundRobinConfig) GetHealths() *[]atomic.Bool {
	return &rr.health
}

func (wrr *WeightedRoundRobinConfig) GetHealth(index int) bool {
	return wrr.health[index].Load()
}

func (wrr *WeightedRoundRobinConfig) SetHealth(newHealth []atomic.Bool) {
	wrr.health = newHealth
}

func (wrr *WeightedRoundRobinConfig) SetHealthByIndex(index int, health bool) {
	wrr.health[index].Store(health)
}

func (wrr *WeightedRoundRobinConfig) SetBackends(backends []backendConfig.BackendConfig) {
	wrr.backends = backends
}

func (wrr *WeightedRoundRobinConfig) GetUrl(index int) string {
	return wrr.backends[index].Url
}

func (wrr *WeightedRoundRobinConfig) GetBackendsLength() int {
	return len(wrr.backends)
}

func NewWeightedRoundRobinConfig(backends []backendConfig.BackendConfig) *WeightedRoundRobinConfig {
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

	var WeightedRoundRobin WeightedRoundRobinConfig
	WeightedRoundRobin.SetHealth(newHealth)
	WeightedRoundRobin.SetBackends(newBackends)

	return &WeightedRoundRobin
}
