package config

import "time"

type Config struct {
	Listen  string            `yaml:"listen"`
	Input   InputConfig       `yaml:"input"`
	Loki    LokiConfig        `yaml:"loki"`
	Devices map[string]string `yaml:"devices"`
}

type InputConfig struct {
	UDP UDPConfig `yaml:"udp"`
}

type UDPConfig struct {
	QueueSize int `yaml:"queue_size"`
}

type LokiConfig struct {
	URL     string            `yaml:"url"`
	Timeout time.Duration     `yaml:"timeout"`
	Labels  LokiLabels        `yaml:"labels"`
	Batch   BatchConfig       `yaml:"batch"`
	Headers map[string]string `yaml:"headers,omitempty"`

	BasicAuth          BasicAuthConfig `yaml:"basic_auth,omitempty"`
	InsecureSkipVerify bool            `yaml:"insecure_skip_verify,omitempty"`
}

type BasicAuthConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type LokiLabels struct {
	Job string `yaml:"job"`
}

type BatchConfig struct {
	MaxItems int           `yaml:"max_items"`
	MaxWait  time.Duration `yaml:"max_wait"`
}
