package config

import (
	"os"
	"gopkg.in/yaml.v3"
)

// Config is the main configuration structure that maps to the YAML file.
type Config struct {
	NATS      NATSConfig      `yaml:"nats"`
	Server    ServerConfig    `yaml:"server"`
	PVE       PVEConfig       `yaml:"pve"`
	Playbooks PlaybooksConfig `yaml:"playbooks"`
	OpenWrt   OpenWrtConfig   `yaml:"openwrt"`
}

// NATSConfig holds settings for the embedded NATS server.
type NATSConfig struct {
	Enabled          bool     `yaml:"enabled"`
	ListenAddress    string   `yaml:"listen_address"`
	ClusterAddress   string   `yaml:"cluster_address"`
	WebsocketAddress string   `yaml:"websocket_address"`
	Routes           []string `yaml:"routes"`
}

// ServerConfig holds server-related settings.
type ServerConfig struct {
	ListenAddress      string `yaml:"listen_address"`
	APIKey             string `yaml:"api_key"`
	CORSAllowedOrigin string `yaml:"cors_allowed_origin"`
}

// PVEConfig holds Proxmox VE related settings.
type PVEConfig struct {
	Enabled            bool   `yaml:"enabled"`
	APIURL             string `yaml:"api_url"`
	APITokenID         string `yaml:"api_token_id"`
	APITokenSecret     string `yaml:"api_token_secret"`
	InsecureSkipVerify bool   `yaml:"insecure_skip_verify"`
}

// PlaybooksConfig holds playbook-related settings.
type PlaybooksConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Directory string `yaml:"directory"`
}

// OpenWrtConfig holds OpenWrt/iStoreOS related settings.
type OpenWrtConfig struct {
	Enabled  bool   `yaml:"enabled"`
	APIURL   string `yaml:"api_url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// LoadConfig reads a YAML file and then overrides values with environment variables if they exist.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	
	overrideWithEnv("BRAIN_AGENT_API_KEY", &cfg.Server.APIKey)
	overrideWithEnv("BRAIN_AGENT_PVE_TOKEN_ID", &cfg.PVE.APITokenID)
	overrideWithEnv("BRAIN_AGENT_PVE_TOKEN_SECRET", &cfg.PVE.APITokenSecret)
	overrideWithEnv("BRAIN_AGENT_OPENWRT_PASSWORD", &cfg.OpenWrt.Password)
	
	return &cfg, nil
}

// overrideWithEnv checks for an environment variable and updates the target string pointer if it exists.
func overrideWithEnv(envVar string, target *string) {
	if value, exists := os.LookupEnv(envVar); exists {
		*target = value
	}
}
