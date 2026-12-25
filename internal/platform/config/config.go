package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Database struct {
	Host     string
	Name     string
	User     string
	Password string
}

func LoadDatabase() (Database, error) {
	host, errHost := required("DB_HOST")
	name, errName := required("DB_NAME")
	user, errUser := required("DB_USER")
	password, errPassword := requiredFile("DB_PASSWORD_FILE")
	if err := errors.Join(errHost, errName, errUser, errPassword); err != nil {
		return Database{}, err
	}
	return Database{Host: host, Name: name, User: user, Password: password}, nil
}

func required(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("missing %s", key)
	}
	return value, nil
}

func requiredFile(key string) (string, error) {
	path, err := required(key)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", key, err)
	}
	value := strings.TrimRight(string(content), "\r\n")
	if value == "" {
		return "", fmt.Errorf("empty file in %s", key)
	}
	return value, nil
}
