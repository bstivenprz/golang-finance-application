package config

import (
	"fmt"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Database string
	APIKey   string
}

var (
	cfg  *Config
	once sync.Once
)

func Load(path string) (*Config, error) {
	var err error
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(path)
	viper.AddConfigPath(".")

	if e := viper.ReadInConfig(); e != nil {
		err = fmt.Errorf("error reading config: %w", e)
		return nil, err
	}

	cfg = &Config{}
	if e := viper.Unmarshal(cfg); e != nil {
		err = fmt.Errorf("error parsing config: %w", e)
		return nil, err
	}
	return cfg, nil
}

func Get() *Config {
	if cfg == nil {
		panic("config is not initialized")
	}
	return cfg
}
