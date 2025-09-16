package backendConfig

type BackendConfig struct {
	Url     string `yaml:"url"`
	Enabled bool   `yaml:"enabled"`
	Weight  int    `yaml:"weight"`
}

func NewBackendConfig(url string, enabled bool, weight int) *BackendConfig {
	return &BackendConfig{Url: url, Enabled: enabled, Weight: weight}
}
