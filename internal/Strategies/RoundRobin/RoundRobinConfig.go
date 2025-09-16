package RoundRobin

import (
	"GoLoadBalancer/internal/backendConfig"
	"sync/atomic"
)

type RoundRobinBackend struct {
	backend []backendConfig.BackendConfig
	health  []atomic.Bool
}

func (rr *RoundRobinBackend) GetBackends() *[]backendConfig.BackendConfig {
	return &rr.backend
}

func (rr *RoundRobinBackend) GetHealths() *[]atomic.Bool {
	return &rr.health
}

func (rr *RoundRobinBackend) GetHealth(index int) bool {
	return rr.health[index].Load()
}

func (rr *RoundRobinBackend) GetBackendsLength() int {
	return len(rr.backend)
}

func (rr *RoundRobinBackend) GetUrl(index int) string {
	return rr.backend[index].Url
}

func (rr *RoundRobinBackend) SetBackend(backend []backendConfig.BackendConfig) {
	rr.backend = backend
}

func (rr *RoundRobinBackend) SetHealth(health []atomic.Bool) {
	rr.health = health
}

func (rr *RoundRobinBackend) SetHealthByIndex(index int, health bool) {
	rr.health[index].Store(health)
}

func NewRoundRobinBackend(backends []backendConfig.BackendConfig) *RoundRobinBackend {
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

	var rr RoundRobinBackend

	rr.SetBackend(newBackends)
	rr.SetHealth(newHealth)

	return &rr
}
