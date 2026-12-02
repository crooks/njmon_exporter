package config

import (
	"flag"
	"os"

	"gopkg.in/yaml.v2"
)

// Flags are the command line Flags
type Flags struct {
	Config string
	Debug  bool
}

// Config contains the njmon_exporter configuration data
type Config struct {
	NJmon struct {
		Address string `yaml:"address"`
		Port    string `yaml:"port"`
	} `yaml:"njmon"`
	Logging struct {
		Journal  bool   `yaml:"journal"`
		LevelStr string `yaml:"level"`
	} `yaml:"logging"`
	Exporter struct {
		Address string `yaml:"address"`
		Port    string `yaml:"port"`
	} `yaml:"exporter"`
	Exclude struct {
		Regex []string `yaml:"regexs"`
		Str   []string `yaml:"strings"`
	} `yaml:"exclude_hosts"`
	InstanceLabel struct {
		Name      string   `yaml:"label_name"`
		Hit       string   `yaml:"label_hit"`
		Miss      string   `yaml:"label_miss"`
		Instances []string `yaml:"hit_instances"`
	} `yaml:"instance_label"`
	Thresholds struct {
		// AliveTimeout is the period of time (in seconds) a host is considered alive without checking in.
		AliveTimeout int `yaml:"alive_timeout"`
		// ConnectionTimeout is the maximum time (in seconds) to wait for data.
		ConnectionTimeout int `yaml:"connection_timeout"`
	} `yaml:"thresholds"`
}

// ParseConfig imports a yaml formatted config file into a Config struct
func ParseConfig(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	cfg := new(Config)
	if err := yaml.NewDecoder(file).Decode(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseFlags processes the arguments passed on the command line, in the standard format: --foo=bar
func ParseFlags() *Flags {
	f := new(Flags)
	addFlags(flag.CommandLine, f)
	flag.Parse()
	return f
}

// addFlags defines the command line flags on fs, storing their values in f.
func addFlags(fs *flag.FlagSet, f *Flags) {
	fs.StringVar(&f.Config, "config", "njmon_exporter.yml", "Path to njmon_exporter configuration file")
	fs.BoolVar(&f.Debug, "debug", false, "Expand logging with Debug level messaging and format")
}
