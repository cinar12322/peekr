package main

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Refresh string `yaml:"refresh"`
	Widgets struct {
		CPU     bool `yaml:"cpu"`
		Memory  bool `yaml:"memory"`
		Disk    bool `yaml:"disk"`
		Network bool `yaml:"network"`
		Docker  bool `yaml:"docker"`
		Ollama  bool `yaml:"ollama"`
		Tasks   bool `yaml:"tasks"`
	} `yaml:"widgets"`
	Theme string `yaml:"theme"`
}

func LoadConfig() (*Config, error) {
	config := &Config{}
	
	// Try current directory first
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		// Try ~/.config/peekr/config.yaml
		home, _ := os.UserHomeDir()
		data, err = os.ReadFile(filepath.Join(home, ".config", "peekr", "config.yaml"))
		if err != nil {
			return nil, err
		}
	}

	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
