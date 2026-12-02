package config

import (
	"flag"
	"reflect"
	"testing"
)

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig("njmon_exporter.yml")
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}
	tests := []struct {
		name      string
		got, want interface{}
	}{
		{"NJmon.Address", cfg.NJmon.Address, "127.0.0.1"},
		{"NJmon.Port", cfg.NJmon.Port, "8086"},
		{"Exporter.Address", cfg.Exporter.Address, "127.0.0.1"},
		{"Exporter.Port", cfg.Exporter.Port, "9772"},
		{"Logging.Journal", cfg.Logging.Journal, false},
		{"Logging.LevelStr", cfg.Logging.LevelStr, "trace"},
		{"Thresholds.AliveTimeout", cfg.Thresholds.AliveTimeout, 300},
		{"Thresholds.ConnectionTimeout", cfg.Thresholds.ConnectionTimeout, 10},
		{"InstanceLabel.Name", cfg.InstanceLabel.Name, "env"},
		{"InstanceLabel.Hit", cfg.InstanceLabel.Hit, "prod"},
		{"InstanceLabel.Miss", cfg.InstanceLabel.Miss, "dev"},
		{"InstanceLabel.Instances", cfg.InstanceLabel.Instances, []string{"myprodhostname"}},
	}
	for _, tt := range tests {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestParseConfigMissingFile(t *testing.T) {
	if _, err := ParseConfig("does_not_exist.yml"); err == nil {
		t.Fatal("expected an error for a missing config file")
	}
}

func TestFlags(t *testing.T) {
	tests := []struct {
		args []string
		want Flags
	}{
		{nil, Flags{Config: "njmon_exporter.yml", Debug: false}},
		{[]string{"--config=/etc/foo.yml", "--debug"}, Flags{Config: "/etc/foo.yml", Debug: true}},
	}
	for _, tt := range tests {
		var got Flags
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		addFlags(fs, &got)
		if err := fs.Parse(tt.args); err != nil {
			t.Fatalf("args %v: %v", tt.args, err)
		}
		if got != tt.want {
			t.Errorf("args %v: got %+v, want %+v", tt.args, got, tt.want)
		}
	}
}
