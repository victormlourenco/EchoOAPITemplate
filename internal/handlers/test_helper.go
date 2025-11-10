package handlers

import (
	"github.com/victorlourenco/echo-oapi-template/pkg/config"

	"go.uber.org/zap"
)

func getTestConfig() *config.Config {
	return &config.Config{
		App: config.AppConfig{
			Env:      "test",
			LogLevel: "debug",
		},
		Server: config.ServerConfig{
			Port: "8080",
		},
	}
}

func getTestLogger() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	return logger
}
