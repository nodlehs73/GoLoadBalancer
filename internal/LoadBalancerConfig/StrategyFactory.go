package LoadBalancerConfig

import (
	"GoLoadBalancer/internal/Strategies/Interfaces"
	"GoLoadBalancer/internal/Strategies/IpHash"
	"GoLoadBalancer/internal/Strategies/LeastConnections"
	"GoLoadBalancer/internal/Strategies/RoundRobin"
	"GoLoadBalancer/internal/Strategies/WeightedRoundRobin"
	"errors"
	"fmt"
	"strings"
)

func StrategyFactory(config LoadBalancerConfig) (Interfaces.Strategy, error) {
	hasEnabledBackend := false

	for _, backend := range config.Backends {
		if backend.Enabled {
			hasEnabledBackend = true
			break
		}
	}

	if !hasEnabledBackend {
		return nil, errors.New("No available backend")
	}

	switch normalizeStrategyName(config.Strategy) {
	case "roundrobin":
		return RoundRobin.NewRoundRobinStrategy(config.Backends), nil
	case "leastconnections":
		return LeastConnections.NewLeastConnectionsStrategy(config.Backends), nil
	case "weightedroundrobin":
		return WeightedRoundRobin.NewWeightedRoundRobinStrategy(config.Backends), nil
	case "iphash":
		return IpHash.NewIpHashStrategy(config.Backends), nil
	default:
		return nil, fmt.Errorf("unknown strategy %q", config.Strategy)
	}
}

func normalizeStrategyName(name string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(name))
}
