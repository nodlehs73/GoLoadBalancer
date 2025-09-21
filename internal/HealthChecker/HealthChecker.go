package HealthChecker

import (
	"GoLoadBalancer/internal/LoadBalancerConfig"
	"GoLoadBalancer/internal/Strategies/Interfaces"
	"GoLoadBalancer/internal/backendConfig"
	"GoLoadBalancer/internal/metrics"
	"net"
	"sync/atomic"
	"time"
)

func RunHealthChecker(config *LoadBalancerConfig.LoadBalancerConfig, strategy Interfaces.Strategy) {
	healthConfig := config.HealthCheck

	strategyData := strategy.GetBackendConfig()
	healths := *strategyData.GetHealths()
	backends := *strategyData.GetBackends()

	retries := healthConfig.Retries
	timeout := healthConfig.Timeout

	checkAll(backends, healths, retries, timeout)

	timeTicker := time.NewTicker(healthConfig.Interval)
	defer timeTicker.Stop()

	for range timeTicker.C {
		checkAll(backends, healths, retries, timeout)
	}
}

func checkAll(backends []backendConfig.BackendConfig, healths []atomic.Bool, retries int, timeout time.Duration) {
	for index, backend := range backends {
		healthy := isReachable(backend.Url, retries, timeout)
		healths[index].Store(healthy)

		healthValue := 0.0

		if healthy {
			healthValue = 1
		}

		metrics.BackendHealth.WithLabelValues(backend.Url).Set(healthValue)
	}
}

func isReachable(url string, retries int, timeout time.Duration) bool {
	for retryIndex := 0; retryIndex < retries; retryIndex++ {
		connection, err := net.DialTimeout("tcp", url, timeout)

		if err == nil {
			connection.Close()

			return true
		}
	}

	return false
}
