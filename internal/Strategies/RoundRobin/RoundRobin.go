package RoundRobin

import (
	"GoLoadBalancer/internal/Strategies/Connection"
	"GoLoadBalancer/internal/backendConfig"
	"GoLoadBalancer/internal/interfaces"
	"errors"
	"fmt"
	"net"
	"sync"
)

type RoundRobinStrategy struct {
	backends            RoundRobinBackend
	currentBackendIndex int
	mutex               sync.Mutex
}

func (rr *RoundRobinStrategy) GetBackendConfig() interfaces.Config {
	return &rr.backends
}

func NewRoundRobinStrategy(backends []backendConfig.BackendConfig) *RoundRobinStrategy {
	var newRoundRobinStrategy RoundRobinStrategy

	newRoundRobinStrategy.backends = *NewRoundRobinBackend(backends)

	return &newRoundRobinStrategy
}

func (rr *RoundRobinStrategy) GetNextUrl() (string, error) {
	rr.mutex.Lock()
	defer rr.mutex.Unlock()

	backendsLength := rr.backends.GetBackendsLength()
	fmt.Println(backendsLength)

	for offset := 1; offset <= backendsLength; offset++ {
		newBackendIndex := (rr.currentBackendIndex + offset) % backendsLength

		if rr.backends.GetHealth(newBackendIndex) == true {
			fmt.Println(newBackendIndex)
			rr.currentBackendIndex = newBackendIndex

			return rr.backends.GetUrl(newBackendIndex), nil
		}
	}

	return "", errors.New("No available backend")
}

func (rr *RoundRobinStrategy) RunNextConnection(connection net.Conn) {
	url, err := rr.GetNextUrl()
	fmt.Println(url)

	if err != nil {
		fmt.Printf("Error getting next connection: %v\n", err)

		return
	}

	Connection.HandleConnection(connection, url)
}
