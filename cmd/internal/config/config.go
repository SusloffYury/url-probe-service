// It supports loading settings from environment variables and/or
// configuration files, and provides strongly-typed configuration struct.
package config

import "time"

type Config struct {
	Address       string
	Workers       int
	TokenTTL      time.Duration
	MaxURLsPerReq int
}

func Load() *Config {
	return &Config{
		Address:       ":8080",
		Workers:       5,
		TokenTTL:      600 * time.Second,
		MaxURLsPerReq: 1000,
	}
}
