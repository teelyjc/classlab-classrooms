package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func Load(configPath string) (*ConfigSpecs, error) {
	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// var decoder = json.NewDecoder(file)
	decoder := yaml.NewDecoder(file)

	var config ConfigSpecs
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
