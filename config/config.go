package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Logging struct {
		Level string `yaml:"level"`
		File  string `yaml:"file"`
	} `yaml:"logging"`
	Jobs []JobConfig `yaml:"jobs"`
}

type JobConfig struct {
	Name       string `yaml:"name"`
	Type       string `yaml:"type"`
	Connection struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Database string `yaml:"database"`
		Password string `yaml:"password"`
	} `yaml:"connection"`
	Schedule    string `yaml:"schedule"`
	Compression string `yaml:"compression"`
	Storage     struct {
		Type   string `yaml:"type"`
		Path   string `yaml:"path"`
		Bucket string `yaml:"bucket"`
		Prefix string `yaml:"prefix"`
	} `yaml:"storage"`
}

func LoadConfig(file string) (*Config, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); 
	err != nil {
		return nil, err
	}
	return &cfg, nil
}