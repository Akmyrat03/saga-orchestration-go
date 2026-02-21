package main

type (
	config struct {
		Server serverConfig `yaml:"server"`
		Store  storeConfig  `yaml:"store"`
	}

	serverConfig struct {
		Port int `yaml:"port"`
	}

	storeConfig struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		DbName   string `yaml:"dbname"`
	}
)
