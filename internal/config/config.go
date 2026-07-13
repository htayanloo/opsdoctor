package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type AIConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Provider  string `mapstructure:"provider"`
	APIKey    string `mapstructure:"api_key"`
	BaseURL   string `mapstructure:"base_url"`
	Model     string `mapstructure:"model"`
	TimeoutMs int    `mapstructure:"timeout_ms"`
}

type Config struct {
	Theme                  string   `mapstructure:"theme"`
	TimeoutSec             int      `mapstructure:"timeout_sec"`
	WorkerCount            int      `mapstructure:"worker_count"`
	DNSResolvers           []string `mapstructure:"dns_resolvers"`
	InternalDNSServers     []string `mapstructure:"internal_dns_servers"`
	SSLExpiryWarningDays   int      `mapstructure:"ssl_expiry_warning_days"`
	PingIntervalMs         int      `mapstructure:"ping_interval_ms"`
	PingPacketCount        int      `mapstructure:"ping_packet_count"`
	TracerouteMode         string   `mapstructure:"traceroute_mode"` // "icmp", "udp", "tcp"
	ASNProvider            string   `mapstructure:"asn_provider"`
	HTTPUserAgent          string   `mapstructure:"http_user_agent"`
	HistoryEnabled         bool     `mapstructure:"history_enabled"`
	HistoryRetentionDays   int      `mapstructure:"history_retention_days"`
	Proxy                  string   `mapstructure:"proxy"`
	DefaultExportDirectory string   `mapstructure:"default_export_directory"`
	AI                     AIConfig `mapstructure:"ai"`
}

func Load() (*Config, error) {
	viper.SetEnvPrefix("OPSDOCTOR")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("theme", "dark")
	viper.SetDefault("timeout_sec", 30)
	viper.SetDefault("worker_count", 4)
	viper.SetDefault("dns_resolvers", []string{
		"1.1.1.1",        // Cloudflare
		"8.8.8.8",        // Google
		"9.9.9.9",        // Quad9
		"208.67.222.222", // OpenDNS
		"94.140.14.14",   // AdGuard
	})
	viper.SetDefault("internal_dns_servers", []string{})
	viper.SetDefault("ssl_expiry_warning_days", 14)
	viper.SetDefault("ping_interval_ms", 1000)
	viper.SetDefault("ping_packet_count", 4)
	viper.SetDefault("traceroute_mode", "udp")
	viper.SetDefault("asn_provider", "cymru")
	viper.SetDefault("http_user_agent", "OpsDoctor/1.0")
	viper.SetDefault("history_enabled", true)
	viper.SetDefault("history_retention_days", 30)
	viper.SetDefault("proxy", "")
	viper.SetDefault("ai.enabled", false)
	viper.SetDefault("ai.provider", "ollama")
	viper.SetDefault("ai.api_key", "")
	viper.SetDefault("ai.base_url", "http://localhost:11434/v1")
	viper.SetDefault("ai.model", "llama3")
	viper.SetDefault("ai.timeout_ms", 120000)

	home, err := os.UserHomeDir()
	var configDir string
	if err == nil {
		configDir = filepath.Join(home, ".config", "opsdoctor")
		viper.AddConfigPath(configDir)
	}
	viper.AddConfigPath(".") // Fallback to current directory

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		// If config file doesn't exist, it's fine, we fallback to defaults or env vars
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Make sure export directory is absolute and exists or defaults to home
	if cfg.DefaultExportDirectory == "" && home != "" {
		cfg.DefaultExportDirectory = filepath.Join(home, "Downloads")
	}

	return &cfg, nil
}

func (c *Config) Save() error {
	viper.Set("theme", c.Theme)
	viper.Set("timeout_sec", c.TimeoutSec)
	viper.Set("worker_count", c.WorkerCount)
	viper.Set("dns_resolvers", c.DNSResolvers)
	viper.Set("internal_dns_servers", c.InternalDNSServers)
	viper.Set("ssl_expiry_warning_days", c.SSLExpiryWarningDays)
	viper.Set("ping_interval_ms", c.PingIntervalMs)
	viper.Set("ping_packet_count", c.PingPacketCount)
	viper.Set("traceroute_mode", c.TracerouteMode)
	viper.Set("asn_provider", c.ASNProvider)
	viper.Set("http_user_agent", c.HTTPUserAgent)
	viper.Set("history_enabled", c.HistoryEnabled)
	viper.Set("history_retention_days", c.HistoryRetentionDays)
	viper.Set("proxy", c.Proxy)
	viper.Set("default_export_directory", c.DefaultExportDirectory)

	viper.Set("ai.enabled", c.AI.Enabled)
	viper.Set("ai.provider", c.AI.Provider)
	viper.Set("ai.api_key", c.AI.APIKey)
	viper.Set("ai.base_url", c.AI.BaseURL)
	viper.Set("ai.model", c.AI.Model)
	viper.Set("ai.timeout_ms", c.AI.TimeoutMs)

	err := viper.WriteConfig()
	if err != nil {
		home, _ := os.UserHomeDir()
		configDir := filepath.Join(home, ".config", "opsdoctor")
		err = os.MkdirAll(configDir, 0755)
		if err != nil {
			return err
		}
		configPath := filepath.Join(configDir, "config.yaml")
		return viper.WriteConfigAs(configPath)
	}
	return nil
}
