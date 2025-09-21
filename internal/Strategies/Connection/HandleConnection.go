package Connection

import (
	"GoLoadBalancer/internal/metrics"
	"fmt"
	"io"
	"net"
	"time"
)

const dialTimeout = 5 * time.Second

func RejectConnection(connection net.Conn) {
	metrics.ConnectionsTotal.WithLabelValues("no_backend").Inc()

	connection.Close()
}

func HandleConnection(connection net.Conn, url string) {
	defer connection.Close()

	start := time.Now()

	backendConnection, err := net.DialTimeout("tcp", url, dialTimeout)

	metrics.BackendDialDuration.WithLabelValues(url).Observe(time.Since(start).Seconds())

	if err != nil {
		metrics.ConnectionsTotal.WithLabelValues("backend_error").Inc()
		fmt.Printf("Failed to connect to backend '%s' : '%v'\n", url, err)
		return
	}

	defer backendConnection.Close()

	metrics.ConnectionsTotal.WithLabelValues("success").Inc()

	done := make(chan struct{}, 2)

	go pipe(backendConnection, connection, done)
	go pipe(connection, backendConnection, done)

	<-done
	<-done
}

func pipe(destination net.Conn, source net.Conn, done chan<- struct{}) {
	_, err := io.Copy(destination, source)

	if err != nil {
		destination.Close()
		source.Close()
	} else if tcpConnection, ok := destination.(*net.TCPConn); ok {
		tcpConnection.CloseWrite()
	} else {
		destination.Close()
	}

	done <- struct{}{}
}
