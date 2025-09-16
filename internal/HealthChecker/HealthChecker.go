package HealthChecker

import (
	"GoLoadBalancer/internal/LoadBalancerConfig"
	"GoLoadBalancer/internal/Strategies/Interfaces"
	"net"
	"time"
)

func RunHealthChecker(config *LoadBalancerConfig.LoadBalancerConfig, strategy Interfaces.Strategy) {
	healthConfig := config.HealthCheck

	timeTicker := time.NewTicker(healthConfig.Interval)
	defer timeTicker.Stop()

	strategyData := strategy.GetBackendConfig()
	healths := strategyData.GetHealths()
	backends := strategyData.GetBackends()

	retries := healthConfig.Retries
	timeout := healthConfig.Timeout

	for range timeTicker.C {
		for index, backend := range *backends {
			url := backend.Url

			madeConnection := false
			for retryIndex := 0; retryIndex < retries; retryIndex++ {
				_, err := net.DialTimeout("tcp", url, timeout)

				if err == nil {
					madeConnection = true
					break
				}
			}

			if !madeConnection {
				(*healths)[index].Store(false)
			} else {
				(*healths)[index].Store(true)
			}
		}
	}
}
