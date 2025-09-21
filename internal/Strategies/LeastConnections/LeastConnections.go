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
	leastConnections.connections = make([]int, leastConnections.backends.GetBackendsLength())

	return &leastConnections
}

func (ll *LeastConnections) AcquireNextUrl() (string, int) {
	ll.mutex.Lock()
	defer ll.mutex.Unlock()

	numBackends := ll.backends.GetBackendsLength()

	minIndex := -1
	found := false
	minConnections := math.MaxInt

	for i := 0; i < numBackends; i++ {
		numConnections := ll.connections[i]

		if ll.backends.GetHealth(i) && numConnections < minConnections {
			found = true
			minIndex = i
			minConnections = numConnections
		}
	}

	if found {
		ll.connections[minIndex]++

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
	url, urlIndex := ll.AcquireNextUrl()

	if urlIndex == -1 {
		fmt.Println("Did not find a healthy url")
		Connection.RejectConnection(connection)
		return
	}

	defer ll.ModifyConnectionsByDelta(urlIndex, -1)

	Connection.HandleConnection(connection, url)
}
