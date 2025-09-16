package LoadBalancerConfig

import (
	"GoLoadBalancer/internal/Strategies/Interfaces"
	"GoLoadBalancer/internal/Strategies/IpHash"
	"GoLoadBalancer/internal/Strategies/LeastConnections"
	"GoLoadBalancer/internal/Strategies/RoundRobin"
	"GoLoadBalancer/internal/Strategies/WeightedRoundRobin"
	"errors"
)

func StrategyFactory(config LoadBalancerConfig) (Interfaces.Strategy, error) {
	switch config.Strategy {
	case "RoundRobin":
		return RoundRobin.NewRoundRobinStrategy(config.Backends), nil
	case "LeastConnections":
		return LeastConnections.NewLeastConnectionsStrategy(config.Backends), nil
	case "WeightedRoundRobin":

		return WeightedRoundRobin.NewWeightedRoundRobinStrategy(config.Backends), nil
	case "IpHash":
		return IpHash.NewIpHashStrategy(config.Backends), nil

	default:
		return nil, errors.New("No available backend")
	}
}
