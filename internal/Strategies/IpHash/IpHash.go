package IpHash

import (
	"GoLoadBalancer/internal/Strategies/Connection"
	"GoLoadBalancer/internal/backendConfig"
	"GoLoadBalancer/internal/interfaces"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
)

type IpHash struct {
	backend IpHashConfig
}

func (ip *IpHash) GetBackendConfig() interfaces.Config {
	return &ip.backend
}

func NewIpHashStrategy(backends []backendConfig.BackendConfig) *IpHash {
	var ipHash IpHash

	ipHash.backend = *NewIpHashConfig(backends)

	return &ipHash
}

func (ip *IpHash) GetNextUrl(ipAddress string) (string, error) {
	backendsLength := ip.backend.GetBackendsLength()

	if backendsLength == 0 {
		return "", errors.New("No backends configured")
	}

	ipAddressHash256 := sha256.Sum256([]byte(ipAddress))
	backendIndex := int(binary.BigEndian.Uint64(ipAddressHash256[:8]) % uint64(backendsLength))

	if ip.backend.GetHealthByIndex(backendIndex) == false {
		return "", errors.New("No healthy backend found by ip")
	}

	return ip.backend.GetUrl(backendIndex), nil
}

func (ip *IpHash) RunNextConnection(connection net.Conn) {
	url, err := ip.GetNextUrl(clientHost(connection.RemoteAddr().String()))

	if err != nil {
		fmt.Printf("Failed to get url, %v\n", err)
		Connection.RejectConnection(connection)
		return
	}

	Connection.HandleConnection(connection, url)
}

func clientHost(address string) string {
	host, _, err := net.SplitHostPort(address)

	if err != nil {
		return address
	}

	return host
}
