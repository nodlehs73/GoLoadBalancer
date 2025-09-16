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

func (wrr *WeightedRoundRobinConfig) GetBackendsLenth() int {
	return len(wrr.backends)
}

func NewWeightedRoundRobinConfig(backends []backendConfig.BackendConfig) *WeightedRoundRobinConfig {
	numBackends := len(backends)

	var newHealth []atomic.Bool
	var newBackends []backendConfig.BackendConfig

	for i := 0; i < numBackends; i++ {
		if backends[i].Enabled {
			var healthy atomic.Bool
			healthy.Store(true)

			newHealth = append(newHealth, healthy)
			newBackends = append(newBackends, backends[i])
		}
	}

	var WeightedRoundRobin WeightedRoundRobinConfig
	WeightedRoundRobin.SetHealth(newHealth)
	WeightedRoundRobin.SetBackends(newBackends)

	return &WeightedRoundRobin
}
