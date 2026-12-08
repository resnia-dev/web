package config

import (
	"flag"
	"os"
)

type Config struct {
	Port       int
	BindHost   string
	BaseDomain string
	DataDir    string
}

func Load() *Config {
	cfg := &Config{}
	flag.IntVar(&cfg.Port, "port", 3002, "HTTP listen port")
	flag.StringVar(&cfg.BindHost, "bind", "127.0.0.1", "Bind address")
	flag.StringVar(&cfg.BaseDomain, "domain", "resnia.com", "Base domain")
	flag.StringVar(&cfg.DataDir, "data", "/var/lib/resnia-web", "Data directory")
	flag.Parse()

	if v := os.Getenv("BIND_HOST"); v != "" && cfg.BindHost == "127.0.0.1" {
		cfg.BindHost = v
	}

	return cfg
}
