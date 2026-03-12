package config

import (
	"errors"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all watchdog configuration.
type Config struct {
	// IdentityFile is the path to the enrolled OpenZiti identity JSON.
	IdentityFile string `yaml:"identity_file"`

	// ServiceName is the OpenZiti service hosting the health endpoint.
	ServiceName string `yaml:"service_name"`

	// HealthPath is the HTTP path to probe (default: /health).
	HealthPath string `yaml:"health_path"`

	// CheckInterval is how often to probe (default: 10s).
	CheckInterval time.Duration `yaml:"check_interval"`

	// CheckTimeout is the per-probe HTTP timeout (default: 5s).
	CheckTimeout time.Duration `yaml:"check_timeout"`

	// FailureThreshold is the number of consecutive failures before triggering a restart (default: 3).
	FailureThreshold int `yaml:"failure_threshold"`

	// Cooldown is the minimum time between consecutive restarts (default: 60s).
	Cooldown time.Duration `yaml:"cooldown"`

	// MaxRestarts is the maximum number of restarts before giving up. 0 means unlimited (default: 5).
	MaxRestarts int `yaml:"max_restarts"`

	// RestartCommand is the shell command used to restart the local router.
	RestartCommand string `yaml:"restart_command"`
}

// Load reads and parses the YAML config file at the given path, applying defaults.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	cfg := defaults()
	if err := yaml.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}

	return cfg, cfg.validate()
}

func defaults() *Config {
	return &Config{
		HealthPath:       "/health",
		CheckInterval:    10 * time.Second,
		CheckTimeout:     5 * time.Second,
		FailureThreshold: 3,
		Cooldown:         60 * time.Second,
		MaxRestarts:      5,
	}
}

func (c *Config) validate() error {
	if c.IdentityFile == "" {
		return errors.New("identity_file is required")
	}
	if c.ServiceName == "" {
		return errors.New("service_name is required")
	}
	if c.RestartCommand == "" {
		return errors.New("restart_command is required")
	}
	if c.CheckInterval <= 0 {
		return errors.New("check_interval must be positive")
	}
	if c.CheckTimeout <= 0 {
		return errors.New("check_timeout must be positive")
	}
	if c.FailureThreshold <= 0 {
		return errors.New("failure_threshold must be positive")
	}
	if c.Cooldown < 0 {
		return errors.New("cooldown must be non-negative")
	}
	if c.MaxRestarts < 0 {
		return errors.New("max_restarts must be non-negative")
	}
	return nil
}
