package utils

import (
	"sync"
)

var lock = &sync.Mutex{}

type Config struct {
	page_size int
}

var config_instance *Config

func GetConfig() *Config {
	if config_instance == nil {
		lock.Lock()
		defer lock.Unlock()
		if config_instance == nil {
			config_instance = &Config{page_size: 5}
		}
	}
	return config_instance
}

func (config *Config) GetPageSize() int {
	return config.page_size
}
