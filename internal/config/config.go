package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() Config {
	path, err := getConfigFilePath()
	if err != nil {
		log.Fatal(err)
	}

	reader, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}

	defer func(reader *os.File) {
		_ = reader.Close()
	}(reader)

	decoder := json.NewDecoder(reader)
	var config Config

	err = decoder.Decode(&config)
	if err != nil {
		log.Fatal(err)
	}

	return config
}

func (cfg Config) SetUser(name string) error {
	cfg.CurrentUserName = name

	if err := write(cfg); err != nil {
		return err
	}

	return nil
}

func getConfigFilePath() (string, error) {
	directory, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(directory, configFileName), nil
}

func write(config Config) error {
	encoded, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	path, err := getConfigFilePath()
	if err != nil {
		log.Fatal(err)
	}

	return os.WriteFile(path, encoded, 0644)
}
