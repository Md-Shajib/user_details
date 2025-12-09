package config

import (
	"log"
	"sync"

	"github.com/spf13/viper"
)

var (
	cfg *Config
	once sync.Once
)

func LoadConfig() *Config {
	once.Do(func() {
		v := viper.New()

		// set default config file
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")

		// ENV override yaml
		v.AutomaticEnv()

		if err := v.ReadInConfig(); err != nil {
			log.Println("No config.yml/yaml detected. Using environment only.")
		}

		var c Config
		if err := v.Unmarshal(&c); err != nil {
			log.Fatalf("Fail to load config: %v", err)
		}

		cfg = &c
	})
	return cfg
}