package LoadBalancerConfig

import (
	"GoLoadBalancer/internal/HealthConfig"
	"GoLoadBalancer/internal/backendConfig"
	"errors"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type LoadBalancerConfig struct {
	ListenAddr  string                        `yaml:"listen_addr"`
	Strategy    string                        `yaml:"strategy"`
	MetricsPort string                        `yaml:"metrics_port"`
	Backends    []backendConfig.BackendConfig `yaml:"backends"`
	HealthCheck HealthConfig.HealthConfig     `yaml:"health_check"`
}

func LoadYamlFile(filePath string) (*LoadBalancerConfig, error) {
	configFile, err := os.Open(filePath)

	if err != nil {
		return nil, err
	}

	defer configFile.Close()

	var config LoadBalancerConfig
	decoder := yaml.NewDecoder(configFile)

	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	config.ListenAddr = normalizeAddr(config.ListenAddr, ":8000")
	config.MetricsPort = normalizeAddr(config.MetricsPort, ":9090")

	if config.HealthCheck.Interval <= 0 {
		return nil, errors.New("health_check.interval must be greater than zero")
	}

	if config.HealthCheck.Timeout <= 0 {
		return nil, errors.New("health_check.timeout must be greater than zero")
	}

	if config.HealthCheck.Retries < 1 {
		config.HealthCheck.Retries = 1
	}

	return &config, nil
}

func normalizeAddr(addr string, fallback string) string {
	if addr == "" {
		return fallback
	}

	if !strings.Contains(addr, ":") {
		return ":" + addr
	}

	return addr
}
