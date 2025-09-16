package LeastConnections

import (
	"GoLoadBalancer/internal/Strategies/Connection"
	"GoLoadBalancer/internal/backendConfig"
	"GoLoadBalancer/internal/interfaces"
	"fmt"
	"math"
	"net"
	"sync"
)

type LeastConnections struct {
	backends    LeastConnectionsConfig
	connections []int
	mutex       sync.Mutex
}

func (ll *LeastConnections) GetBackendConfig() interfaces.Config {
	return &ll.backends
}

func NewLeastConnectionsStrategy(backends []backendConfig.BackendConfig) *LeastConnections {
	var leastConnections LeastConnections

	leastConnections.backends = *NewLeastConnectionsConfig(backends)
	leastConnections.connections = make([]int, len(backends))

	return &leastConnections
}

func (ll *LeastConnections) GetNextUrl() (string, int) {
	ll.mutex.Lock()
	defer ll.mutex.Unlock()

	numBackends := ll.backends.GetBackendsLength()

	minIndex := -1
	found := false
	var minConnections int = math.MaxInt64

	for i := 0; i < numBackends; i++ {
		numConnections := ll.connections[i]

		if ll.backends.GetHealth(i) && numConnections < minConnections {
			found = true
			minIndex = i
			minConnections = numConnections
		}
	}

	if found {
		return ll.backends.GetUrl(minIndex), minIndex
	}

	return "", -1
}

func (ll *LeastConnections) ModifyConnectionsByDelta(index int, delta int) {
	ll.mutex.Lock()
	defer ll.mutex.Unlock()

	ll.connections[index] += delta
}

func (ll *LeastConnections) RunNextConnection(connection net.Conn) {
	url, urlIndex := ll.GetNextUrl()

	if urlIndex == -1 {
		fmt.Println("Did not find a healthy url")
		return
	}

	ll.ModifyConnectionsByDelta(urlIndex, 1)
	Connection.HandleConnection(connection, url)
	ll.ModifyConnectionsByDelta(urlIndex, -1)
}
