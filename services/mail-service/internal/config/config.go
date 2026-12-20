package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	SMTP  SMTPConfig  `yaml:"smtp"`
	GRPC  GRPCConfig  `yaml:"grpc"`
	Kafka KafkaConfig `yaml:"kafka"`
	Mail  MailConfig  `yaml:"mail"`
}

type SMTPConfig struct {
	Addr       string `yaml:"addr"`
	MaxMessage int    `yaml:"max_message"`
}

type GRPCConfig struct {
	Addr     string `yaml:"addr"`
	CoreAddr string `yaml:"core_addr"`
}

type KafkaConfig struct {
	Brokers []string `yaml:"brokers"`
	Topic   string   `yaml:"topic"`
}

type MailConfig struct {
	Domain string `yaml:"domain"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &cfg, nil
}
