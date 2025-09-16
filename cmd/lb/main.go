package main

import (
	"GoLoadBalancer/internal/HealthChecker"
	"GoLoadBalancer/internal/LoadBalancerConfig"
	"GoLoadBalancer/internal/metrics"
	"net"
	"time"
)

func main() {
	config, err := LoadBalancerConfig.LoadYamlFile("Config.yaml")

	if err != nil {
		panic(err)
	}

	strategy, err := LoadBalancerConfig.StrategyFactory(*config)
	if err != nil {
		panic(err)
	}

	go HealthChecker.RunHealthChecker(config, strategy)
	go metrics.StartMetricsServer(":9090")
	ln, err := net.Listen("tcp", ":8000")

	if err != nil {
		panic(err)
	}

	defer ln.Close()

	for {
		conn, err := ln.Accept()

		if err != nil {
			metrics.ConnectionsTotal.WithLabelValues("error").Inc()
			continue
		}

		metrics.ConnectionsTotal.WithLabelValues("success").Inc()
		metrics.ActiveConnections.Inc()

		go func() {
			start := time.Now()

			defer func() {
				duration := time.Since(start)

				metrics.ConnectionDuration.Observe(duration.Seconds())
				metrics.ActiveConnections.Dec()
			}()

			strategy.RunNextConnection(conn)
		}()
	}
}

/*
listen_addr: ":8080"
strategy: "least_connections"  # round_robin, least_connections, weighted_round_robin, ip_hash
metrics_port: ":9090"

backends:
  - url: "http://localhost:3001"
    weight: 3
    enabled: true
  - url: "http://localhost:3002"
    weight: 2
    enabled: true
  - url: "http://localhost:3003"
    weight: 1
    enabled: false

health_check:
  type: "http"  # tcp or http
  interval: "30s"
  timeout: "5s"
  endpoint: "/health"
  retries: 3
*/

/*

config {
	backends struct[]
	strategy
	healthcheck struct
	metricsPort
	listenAddr
}

healthcheck {

*/
