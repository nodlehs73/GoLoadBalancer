package interfaces

import (
	"GoLoadBalancer/internal/backendConfig"
	"sync/atomic"
)

type Config interface {
	GetBackends() *[]backendConfig.BackendConfig
	GetHealths() *[]atomic.Bool
}
