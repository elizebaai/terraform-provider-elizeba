package main

import (
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/elizebaai/elizeba-go/connect"
)

type Config struct {
	Connect connect.Config
	Token   string
}

func environmentConfig() (Config, error) {
	var cfg Config
	for name, dst := range map[string]*string{
		"ELIZEBA_ENDPOINT":      &cfg.Connect.Endpoint,
		"ELIZEBA_ISSUER":        &cfg.Connect.Issuer,
		"ELIZEBA_CLIENT_ID":     &cfg.Connect.ClientID,
		"ELIZEBA_CLIENT_SECRET": &cfg.Connect.ClientSecret,
		"ELIZEBA_TOKEN":         &cfg.Token,
	} {
		if value, set := os.LookupEnv(name); set {
			// An empty injected secret must never select the user's keychain.
			if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
				return Config{}, errors.New("Unset unused Elizeba variables and supply nonblank values without surrounding whitespace.")
			}
			*dst = value
		}
	}
	if cfg.Token == "" {
		if cfg.Connect.Issuer == "" || cfg.Connect.ClientID == "" {
			return Config{}, errors.New("Set ELIZEBA_ISSUER and ELIZEBA_CLIENT_ID for WorkOS Connect, or use ELIZEBA_TOKEN alone with the endpoint.")
		}
	} else if cfg.Connect.Issuer != "" || cfg.Connect.ClientID != "" || cfg.Connect.ClientSecret != "" {
		return Config{}, errors.New("ELIZEBA_TOKEN cannot be combined with WorkOS Connect settings.")
	}
	u, err := url.Parse(cfg.Connect.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return Config{}, errors.New("Set ELIZEBA_ENDPOINT to the trusted HTTPS API base URL without credentials, query or fragment.")
	}
	return cfg, nil
}
