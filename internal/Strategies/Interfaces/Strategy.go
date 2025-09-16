package Interfaces

import (
	"GoLoadBalancer/internal/interfaces"
	"net"
)

type Strategy interface {
	RunNextConnection(net.Conn)
	GetBackendConfig() interfaces.Config
}
