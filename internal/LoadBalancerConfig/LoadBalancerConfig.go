package LoadBalancerConfig

import (
	"GoLoadBalancer/internal/HealthConfig"
	"GoLoadBalancer/internal/backendConfig"
	"os"

	"gopkg.in/yaml.v3"
)

type LoadBalancerConfig struct {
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

	if err := decoder.Decode(&config); err == nil {
		return &config, nil
	} else {
		return nil, err
	}
}
