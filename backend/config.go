package main

import "os"

func LoadConfig() *Config {
	return &Config{
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:        os.Getenv("REDIRECT_URL"),
		Port:               os.Getenv("PORT"),
		Environment:        os.Getenv("ENVIRONMENT"),
	}
}

func (c *Config) IsTestEnvironment() bool {
	return c.Environment == "test"
}

