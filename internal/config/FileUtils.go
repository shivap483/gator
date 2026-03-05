package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

func (c Config) SetUser(userName string) Config {
	c.CurrentUserName = userName
	err := write(c)
	if err != nil {
		fmt.Printf("failed to write config. error: %v", err)
	}
	return c
}

func write(cfg Config) error {
	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	jsonBytes, _ := json.Marshal(cfg)
	return os.WriteFile(configPath, jsonBytes, 0644)
}
func read(configPath string) Config {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}
	}
	var cfg Config
	json.Unmarshal(data, &cfg)
	return cfg
}

func ReadConfig() Config {
	configPath, err := getConfigFilePath()
	if err != nil {
		return Config{}
	}
	return read(configPath)
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return homeDir + "/" + configFileName, nil
}
