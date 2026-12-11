package appcfg

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const defaultConfigFile = "config.yaml"

type AppSettings struct {
	OutputFile string `yaml:"output-file"`
	InputFile  string `yaml:"input-file"`
}

func LoadSettings() (AppSettings, error) {
	cfgFile := flag.String("config", defaultConfigFile, "Path to config file")
	flag.Parse()

	srcFile, openErr := os.Open(*cfgFile)
	if openErr != nil {
		return AppSettings{}, fmt.Errorf("failed to open config file: %w", openErr)
	}

	defer func() {
		if closeErr := srcFile.Close(); closeErr != nil {
			panic(fmt.Errorf("failed to close file: %w", closeErr))
		}
	}()

	var settings AppSettings

	if decodeErr := yaml.NewDecoder(srcFile).Decode(&settings); decodeErr != nil {
		return settings, fmt.Errorf("failed to decode YAML file: %w", decodeErr)
	}

	return settings, nil
}
