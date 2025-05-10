package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	GeneralConfig struct {
		TaskSpecPath string `yaml:"task_specification_path"`
		RunAnalyzer  bool   `yaml:"run_analyzer"`
		RunSimulator bool   `yaml:"run_simulator"`
	} `yaml:"general_configuration"`
	SimulatorConfig struct {
		GenerateLogFile      bool   `yaml:"generate_log_file"`
		WCETRandDistribution string `yaml:"wcet_rand_distribution"`
	} `yaml:"simulator_configuration"`
	AnalyzerConfig struct {
		SBFFunction string `yaml:"sbf_function"`
	} `yaml:"analyzer_configuration"`
	PlotterConfig struct {
		SupplyDemandSim       bool `yaml:"supply_demand_simulator"`
		SupplyDemandAnalyzer  bool `yaml:"supply_demand_analyzer"`
		TimingDiagramSim      bool `yaml:"timing_diagram_simulator"`
		TimingDiagramAnalyzer bool `yaml:"timing_diagram_analyzer"`
	} `yaml:"plotter_confguration"`
}

func LoadConfig(configFilePath string) (*Config, error) {
	configFile, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(configFile, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
