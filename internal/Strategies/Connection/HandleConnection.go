package Connection

import (
	"GoLoadBalancer/internal/metrics"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

func HandleConnection(connection net.Conn, url string) {
	defer connection.Close()

	start := time.Now()

	defer func() {
		duration := time.Since(start)

		metrics.BackendDialDuration.WithLabelValues(url).Observe(duration.Seconds())
	}()

	backendConnection, err := net.Dial("tcp", url)

	if err != nil {
		fmt.Printf("Failed to connect to backend '%s' : '%v'\n", url, err)
		return
	}

	defer backendConnection.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		io.Copy(backendConnection, connection)
	}()

	go func() {
		defer wg.Done()

		io.Copy(connection, backendConnection)
	}()

	wg.Wait()
}
