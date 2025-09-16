package WeightedRoundRobin

import (
	"GoLoadBalancer/internal/Strategies/Connection"
	"GoLoadBalancer/internal/backendConfig"
	"GoLoadBalancer/internal/interfaces"
	"errors"
	"fmt"
	"net"
	"sync"
)

type WeightedRoundRobin struct {
	backends      WeightedRoundRobinConfig
	mutex         sync.Mutex
	weights       []int
	currentWeight []int
	currentIndex  int
}

func (wrr *WeightedRoundRobin) GetBackendConfig() interfaces.Config {
	return &wrr.backends
}

func NewWeightedRoundRobinStrategy(backends []backendConfig.BackendConfig) *WeightedRoundRobin {
	var newWeightedRoundRobin WeightedRoundRobin

	newWeightedRoundRobin.backends = *NewWeightedRoundRobinConfig(backends)

	var weights []int
	var currentWeight []int

	for _, backend := range backends {
		weights = append(weights, backend.Weight)
		currentWeight = append(currentWeight, 0)
	}

	newWeightedRoundRobin.weights = weights
	newWeightedRoundRobin.currentWeight = currentWeight

	return &newWeightedRoundRobin
}

func (wrr *WeightedRoundRobin) GetNextUrl() (string, error) {
	wrr.mutex.Lock()
	defer wrr.mutex.Unlock()

	wrr.checkReset()

	for i := 1; i <= len(wrr.weights); i++ {
		offset := (wrr.currentIndex + i) % len(wrr.weights)

		if wrr.backends.GetHealth(offset) && wrr.currentWeight[offset] < wrr.weights[offset] {
			wrr.currentWeight[offset]++

			wrr.currentIndex = offset
			return wrr.backends.GetUrl(offset), nil
		}
	}

	return "", errors.New("no available backend")
}

func (wrr *WeightedRoundRobin) checkReset() {
	freeServer := false

	for i := 0; i < len(wrr.weights); i++ {
		if wrr.weights[i] > wrr.currentWeight[i] {
			freeServer = true
		}
	}

	if !freeServer {
		for i := range wrr.currentWeight {
			wrr.currentWeight[i] = 0
		}
	}
}

func (wrr *WeightedRoundRobin) RunNextConnection(connection net.Conn) {
	url, err := wrr.GetNextUrl()

	if err != nil {
		fmt.Printf("Failed to get next url: %v\n", err)

		return
	}

	Connection.HandleConnection(connection, url)
}
