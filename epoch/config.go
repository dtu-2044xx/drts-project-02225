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
	PlotterConfig struct {
		SupplyDemandSim      bool `yaml:"supply_demand_simulator"`
		SupplyDemandAnalyzer bool `yaml:"supply_demand_analyzer"`
		TimingDiagramSim     bool `yaml:"timing_diagram_simulator"`
		BoxplotSim           bool `yaml:"boxplot_simulator"`
	} `yaml:"plotter_configuration"`
	TimingdiagramConfig struct {
		Start float64 `yaml:"start"`
		End   float64 `yaml:"end"`
		Width int     `yaml:"width"`
	} `yaml:"timingdiagram_configuration"`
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
