package toxics

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Scenarios []Scenario `yaml:"scenarios"`
}

type Scenario struct {
	Name     string  `yaml:"name"`
	Type     string  `yaml:"type"`
	Script   *string `yaml:"script,omitempty"`
	Playbook *string `yaml:"playbook,omitempty"`
	Timeout  int32   `yaml:"timeout"`
	Grafana  struct {
		OffsetRight int64  `yaml:"offset_right"`
		OffsetLeft  int64  `yaml:"offset_left"`
		BaseUrl     string `yaml:"base_url"`
	}
}

func parseConfig() (Config, error) {
	file, err := os.Open("configs/scenarios.yml")
	if err != nil {
		fmt.Printf("Error opening config file: %v\n", err)
		return Config{}, err
	}
	defer file.Close()

	var config Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		fmt.Printf("Error decoding config file: %v\n", err)
		return Config{}, err
	}
	fmt.Println(config.Scenarios[0].Playbook)
	return config, nil
}
