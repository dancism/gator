package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return homeDir + configFileName, nil
}

func write(cfg Config) error {
	jsonconf, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(path, jsonconf, 0700)
	if err != nil {
		return err
	}

	return nil
}

const configFileName = "/.gatorconfig.json"

func Read() Config {
	var conf Config
	path, err := getConfigFilePath()
	if err != nil {
		panic(err)
	}

	jsonFile, err := os.Open(path)

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		panic(err)
	}

	err = json.Unmarshal(byteValue, &conf)
	if err != nil {
		panic(err)
	}
	return conf
}

func (c Config) SetUser(username string) error {
	c.CurrentUserName = username
	err := write(c)
	if err != nil {
		return err
	}
	return nil
}

func (c Config) ResetUser() error {
	c.CurrentUserName = ""
	err := write(c)
	if err != nil {
		return err
	}
	return nil
}
