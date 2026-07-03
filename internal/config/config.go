package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Format          string
	Output          string
	Quiet           bool
	Verbose         bool
	Timeout         time.Duration
	Threads         int
	Proxy           string
	UserAgent       string
	FollowRedirects bool
	Color           bool
	ConfigFile      string
}

func Defaults() Config {
	return Config{
		Format:          "terminal",
		Timeout:         10 * time.Second,
		Threads:         4,
		UserAgent:       "DevDoctor/0.1.0 (+https://github.com/giftbalogun/devdoctor)",
		FollowRedirects: true,
		Color:           true,
	}
}

func Load(configFile string) (Config, error) {
	cfg := Defaults()
	v := viper.New()
	v.SetConfigName("config")
	v.AddConfigPath("$HOME/.devdoctor")
	v.AddConfigPath(".")
	if configFile != "" {
		v.SetConfigFile(configFile)
		cfg.ConfigFile = configFile
	}

	v.SetDefault("timeout", cfg.Timeout)
	v.SetDefault("threads", cfg.Threads)
	v.SetDefault("user_agent", cfg.UserAgent)
	v.SetDefault("follow_redirects", cfg.FollowRedirects)
	v.SetDefault("color", cfg.Color)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok && configFile != "" {
			return cfg, fmt.Errorf("read config: %w", err)
		}
	}

	cfg.Timeout = v.GetDuration("timeout")
	cfg.Threads = v.GetInt("threads")
	cfg.Proxy = strings.TrimSpace(v.GetString("proxy"))
	cfg.UserAgent = strings.TrimSpace(v.GetString("user_agent"))
	cfg.FollowRedirects = v.GetBool("follow_redirects")
	cfg.Color = v.GetBool("color")
	if cfg.Threads < 1 {
		cfg.Threads = 1
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = Defaults().UserAgent
	}
	return cfg, nil
}
