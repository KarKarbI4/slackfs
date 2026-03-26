package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/ini.v1"
)

type AuthConfig struct {
	Token string
}

func loadAuth() (*AuthConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(home, ".slack-fuse", "auth")
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	token := cfg.Section("").Key("token").String()
	if token == "" {
		return nil, fmt.Errorf("token is required in %s", path)
	}

	return &AuthConfig{
		Token: token,
	}, nil
}
