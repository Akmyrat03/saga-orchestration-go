package main

type config struct {
	Server serverConfig `yaml:"server"`
	Store  storeConfig  `yaml:"store"`
}

type serverConfig struct {
	Port int `yaml:"port"`
}

type storeConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DbName   string `yaml:"dbname"`
}
