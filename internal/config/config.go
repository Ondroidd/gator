package config

import (
	"encoding/json"
	"os"
)

const configFileName = "/.gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(userName string) error {
	// set user name
	c.CurrentUserName = userName

	// write to configFileName
	return write(*c)
}

func getConfigFilePath() (string, error) {
	// get user's home dir
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// build config file path
	configFilePath := homeDir + configFileName

	return configFilePath, nil
}

func write(cfg Config) error {
	// get config file path
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	// encode the struct into JSON
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	// write the data to file
	return os.WriteFile(configFilePath, data, 0644)
}

func Read() (Config, error) {
	// get user's home directory
	configFile, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	// read the raw file bytes
	data, err := os.ReadFile(configFile)
	if err != nil {
		return Config{}, err
	}

	// unmarshal the JSON bytes into struct
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}

	// return the struct
	return config, nil
}
