package config

import (
	"os"
	"time"
)

type Config struct {
	Port          string
	NWSBaseURL    string
	UserAgent     string
	ClientTimeout time.Duration
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	nwsURL := os.Getenv("NWS_BASE_URL")
	if nwsURL == "" {
		nwsURL = "https://api.weather.gov"
	}

	userAgent := os.Getenv("USER_AGENT")
	if userAgent == "" {
		userAgent = "WeatherForecastAPI/1.0"
	}

	timeoutStr := os.Getenv("CLIENT_TIMEOUT")
	timeout := 10 * time.Second
	if timeoutStr != "" {
		if t, err := time.ParseDuration(timeoutStr); err == nil {
			timeout = t
		}
	}

	return &Config{
		Port:          port,
		NWSBaseURL:    nwsURL,
		UserAgent:     userAgent,
		ClientTimeout: timeout,
	}
}
