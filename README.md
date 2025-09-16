# Go TCP Load Balancer with Prometheus Monitoring

A production-grade TCP load balancer written in Go, featuring multiple balancing strategies, automatic health checking, and comprehensive observability with Prometheus.

## Features

- **Multiple Balancing Strategies:** Supports Round Robin, Least Connections, IP Hash, and Weighted Round Robin.
- **Automatic Failover:** Performs periodic health checks (TCP or HTTP) on backend servers and automatically removes unhealthy backends from the rotation.
- **Configurable:** Fully configurable via a `config.yaml` file.
- **Observable:** Exports detailed metrics in Prometheus format for real-time monitoring of traffic, latency, and backend health.
- **Concurrent:** Built with a highly concurrent architecture using goroutines to handle thousands of simultaneous connections.


## Getting Started

This project is designed to be run with Docker and Docker Compose for a consistent development and testing environment.

### Prerequisites

- Docker
- Docker Compose

### Running the Project

1.  Clone the repository:
    ```sh
    git clone https://github.com/your-username/GoLoadBalancer.git
    cd GoLoadBalancer
    ```

2.  Start the entire stack (load balancer, backends, Prometheus, Grafana):
    ```sh
    docker-compose up --build
    ```

3.  The load balancer is now running and accessible at `localhost:8080`.

## Usage

- **Send Traffic:**
  ```sh
  curl localhost:8000
