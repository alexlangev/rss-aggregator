// package responsible for reading and writing JSON config file
package config

import (
	"encoding/json/v2"
	"log"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	data, err := os.ReadFile(getConfigFilePath())
	if err != nil {
		return Config{}, err
	}

	cfg := Config{}
	if err = json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Export a SetUser method on the Config struct that writes the config struct to the JSON file after setting the current_user_name field.
func SetUser(cfg Config, u string) error {
	cfg.CurrentUserName = u
	err := Write(cfg)
	return err
}

func Write(cfg Config) error {
	// take a config struct
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	fp := getConfigFilePath()
	err = os.WriteFile(fp, data, 0644) // 0644 == -rw-r--r-- which is default
	if err != nil {
		return err
	}

	return nil
}

// get complete fp of the config file
func getConfigFilePath() string {
	fp, err := os.UserHomeDir()
	if err != nil {
		// TODO different error handling?
		log.Fatal(err)
	}
	return filepath.Join(fp, configFileName)
}
