package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	Mode           int    `yaml:"mode"`
	VirtualAddress string `yaml:"virtual_address"`
	ListenPort     int    `yaml:"listen_port"`
	Endpoint       string `yaml:"endpoint"`
}

func MustLoad() *Config {
	var cfg Config

	if err := cleanenv.ReadConfig("../config.yaml", &cfg); err != nil {
		panic("failed to load config: " + err.Error())
	}

	return &cfg
}
