package HealthConfig

import "time"

type HealthConfig struct {
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
	Endpoint string        `yaml:"endpoint"`
	Retries  int           `yaml:"retries"`
}

//func NewHealthConfig(endpoint string, retries int, interval time.Duration, timeout time.Duration) *HealthConfig {
//	return &HealthConfig{interval: interval, endpoint: endpoint, retries: retries, timeout: timeout}
//}
