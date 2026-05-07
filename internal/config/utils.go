package config

import (
	"encoding/json"
	"os"
)

func Read() (Config, error) {

	config := Config{}

	cPath, err := getConfigPath()
	if err != nil {
		return config, err
	}

	file, err := os.Open(cPath)
	if err != nil {
		return config, err
	}

	defer file.Close()
	decoder := json.NewDecoder(file)
	if err = decoder.Decode(&config); err != nil {
		return config, err
	}

	return config, nil
}

func (c *Config) SetUser(userName string) error {
	c.CurrentUserName = userName
	return write(*c)
}
