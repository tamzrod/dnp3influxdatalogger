// DNP3 Influx Data Logger
// A data logging application that polls DNP3 outstations and writes measurements to InfluxDB.
package main

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration
type Config struct {
	Outstation OutstationConfig `yaml:"outstation"`
	InfluxDB  InfluxDBConfig  `yaml:"influxdb"`
}

// OutstationConfig holds DNP3 outstation connection settings
type OutstationConfig struct {
	Address string `yaml:"address"`
	Port    int    `yaml:"port"`
}

// InfluxDBConfig holds InfluxDB connection settings
type InfluxDBConfig struct {
	URL    string `yaml:"url"`
	Org    string `yaml:"org"`
	Bucket string `yaml:"bucket"`
	Token  string `yaml:"token"`
}

func main() {
	log.Println("DNP3 Influx Data Logger starting...")

	// Load configuration
	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Configuration loaded from %s", configPath)
	log.Printf("Outstation: %s:%d", config.Outstation.Address, config.Outstation.Port)
	log.Printf("InfluxDB: %s (org: %s, bucket: %s)", config.InfluxDB.URL, config.InfluxDB.Org, config.InfluxDB.Bucket)

	// TODO: Initialize DNP3 client
	// TODO: Initialize InfluxDB writer
	// TODO: Start polling loop
	// TODO: Handle graceful shutdown

	log.Println("DNP3 Influx Data Logger initialized successfully")
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
