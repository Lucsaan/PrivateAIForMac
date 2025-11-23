package config

import (
	"errors"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config holds runtime configuration loaded from YAML and environment variables.
type Config struct {
	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`
	Database struct {
		Path string `yaml:"path"`
	} `yaml:"database"`
	Embedding struct {
		Endpoint string `yaml:"endpoint"`
		Model    string `yaml:"model"`
	} `yaml:"embedding"`
}

// Load reads the YAML file if provided and applies environment overrides.
func Load(path string) (*Config, error) {
	cfg := &Config{}

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if len(data) > 0 {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, err
			}
		}
	}

	applyEnv(cfg)
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8081
	}
	if cfg.Database.Path == "" {
		cfg.Database.Path = "./memory.db"
	}
	if cfg.Embedding.Endpoint == "" {
		cfg.Embedding.Endpoint = "http://localhost:11434/api/embeddings"
	}
	if cfg.Embedding.Model == "" {
		cfg.Embedding.Model = "nomic-embed-text"
	}

	return cfg, nil
}

func applyEnv(cfg *Config) {
	if val := os.Getenv("MEMORY_SERVER_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			cfg.Server.Port = port
		}
	}
	if val := os.Getenv("MEMORY_DB_PATH"); val != "" {
		cfg.Database.Path = val
	}
	if val := os.Getenv("MEMORY_EMBEDDING_ENDPOINT"); val != "" {
		cfg.Embedding.Endpoint = val
	}
	if val := os.Getenv("MEMORY_EMBEDDING_MODEL"); val != "" {
		cfg.Embedding.Model = val
	}
}
