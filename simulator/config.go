package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Features struct {
		CreateLogFiles bool `yaml:"create_log_files"`
	} `yaml:"features"`
}

func LoadConfig(configFilePath string) (*Config, error) {
	configFile, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(configFile, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
