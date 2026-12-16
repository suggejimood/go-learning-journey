package concurrencybasics

import (
	"sync"
	"sync/atomic"
)

type Config struct {
	AppName string
	Port    int
}

var (
	configOnce  sync.Once
	config      *Config
	configLoads atomic.Int32
)

func GetConfig() *Config {
	configOnce.Do(func() {
		configLoads.Add(1)
		config = &Config{AppName: "go-learning-journey", Port: 8080}
	})
	return config
}

func ConfigLoadCount() int {
	return int(configLoads.Load())
}
