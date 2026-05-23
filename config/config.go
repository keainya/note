package config

import (
	"github.com/BurntSushi/toml"
)

type Config struct {
	OAuth   OAuthConfig   `toml:"oauth"`
	Session SessionConfig `toml:"session"`
	Server  ServerConfig  `toml:"server"`
}

type OAuthConfig struct {
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	RedirectURI  string `toml:"redirect_uri"`
	AuthURL      string `toml:"auth_url"`
	TokenURL     string `toml:"token_url"`
	UserinfoURL  string `toml:"userinfo_url"`
}

type SessionConfig struct {
	Secret string `toml:"secret"`
}

type ServerConfig struct {
	Port int `toml:"port"`
}

var AppConfig *Config

func Load(path string) error {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return err
	}
	AppConfig = &cfg
	return nil
}
