package program

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Broker       string
	Username     string
	Password     string
	PollInterval time.Duration
}

func getConfigPath() (string, error) {
	path := os.Getenv("CONFIG_PATH")
	if path != "" {
		return path, nil
	}

	fullExecutablePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	dir, _ := filepath.Split(fullExecutablePath)

	return filepath.Join(dir, "mqtt.json"), nil
}

func LoadConfig() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	config := &Config{
		Broker:       "tcp://localhost:1883",
		PollInterval: 30,
	}
	err = json.NewDecoder(file).Decode(&config)

	return config, err
}

func PrintConfig(config *Config) {
	fmt.Println("===== Configuration =====")
	fmt.Printf("Broker: %s\n", config.Broker)

	if config.Username == "" {
		fmt.Printf("Username: (empty)\n")
	} else {
		fmt.Printf("Username: (set)\n")
	}

	if config.Password == "" {
		fmt.Printf("Password: (empty)\n")
	} else {
		fmt.Printf("Password: (set)\n")
	}

	fmt.Printf("PollInterval: %d seconds\n", config.PollInterval)
	fmt.Println("=========================")
	fmt.Println()
}
