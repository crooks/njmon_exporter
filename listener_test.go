package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/crooks/njmon_exporter/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"github.com/tidwall/gjson"
)

var update = flag.Bool("update", false, "rewrite golden files in testdata")

// sampleNJmon is a cut-down njmon payload covering every section the parser reads.
const sampleNJmon = `{
 "identity": {"hostname": "%HOST%"},
 "timestamp": {"UTC": "2020-01-01T00:00:00"},
 "uptime": {"days": 3, "hours": 4, "minutes": 5},
 "server": {"aix_version": 7.2, "aix_technology_level": 5, "aix_service_pack": 3},
 "config": {"mem_desired": 8192, "mem_max": 16384, "mem_min": 1024, "mem_online": 8192,
            "pcpu_max": 8, "pcpu_online": 4, "vcpus_desired": 4, "vcpus_max": 8, "vcpus_min": 1, "vcpus_online": 4},
 "memory": {"pgsp_free": 100, "pgsp_rsvd": 200, "pgsp_total": 300, "real_free": 400, "real_inuse": 500,
            "real_pinned": 600, "real_process": 700, "real_system": 800, "real_total": 900, "real_user": 1000},
 "cpu_details": {"cpus_active": 4, "cpus_configured": 8, "mhz": 3504},
 "cpu_util": {"idle_pct": 87.3, "kern_pct": 4.7, "user_pct": 7.1, "wait_pct": 0.9},
 "kernel": {"load_avg_1_min": 1.5, "load_avg_5_min": 1.25, "load_avg_15_min": 0.75},
 "%CPULOGICAL%": {"cpu0": {"idle": 55.5, "sys": 11.1, "user": 33.3, "wait": 0.1},
                  "cpu1": {"idle": 97.0, "sys": 1.0, "user": 1.7, "wait": 0.3}},
 "disks": {"hdisk0": {"vg": "rootvg", "size_mb": 65536, "free_mb": 1234.5, "read_mbps": 1.5,
                      "write_mbps": 0.25, "blocksize": 512, "busy": 12.5}},
 "filesystems": {"fs0": {"device": "/dev/hd4", "mount": "/", "size_mb": 2048, "free_mb": 512.5}},
 "network_adapters": {"en0": {"rx_bytes": 1000, "tx_bytes": 2000, "rx_packets": 10, "tx_packets": 20,
                              "rx_packets_dropped": 1, "tx_packets_dropped": 2}},
 "memory_page": {"4KB": {"pgexct": 11, "pgins": 22, "pgouts": 33}}
}`

func samplePayload(host, cpuLogicalKey string) gjson.Result {
	s := strings.NewReplacer("%HOST%", host, "%CPULOGICAL%", cpuLogicalKey).Replace(sampleNJmon)
	return gjson.Parse(s)
}

// TestParseNJmonJSON feeds sample payloads through the parser and compares every resulting metric (except the
// time-dependent clock drift) against a golden file.  Run with -update to regenerate it.
func TestParseNJmonJSON(t *testing.T) {
	cfg = new(config.Config)
	cfg.InstanceLabel.Name = "role"
	cfg.InstanceLabel.Hit = "prod"
	cfg.InstanceLabel.Miss = "other"
	cfg.InstanceLabel.Instances = []string{"hostA"}
	cfg.Exclude.Str = []string{"excluded"}
	initExclude()
	initCollectors()

	h := newHostInfoMap()
	h.parseNJmonJSON(samplePayload("hostA", "cpu_logical"))  // older njmon section name
	h.parseNJmonJSON(samplePayload("hostB", "cpu_logicals")) // newer njmon section name
	h.parseNJmonJSON(samplePayload("excluded", "cpu_logical"))
	h.parseNJmonJSON(gjson.Parse(`{"no": "hostname"}`))

	mfs, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	for _, mf := range mfs {
		name := mf.GetName()
		if !strings.HasPrefix(name, "njmon_") || name == "njmon_clock_drift" {
			continue
		}
		if _, err := expfmt.MetricFamilyToText(&got, mf); err != nil {
			t.Fatal(err)
		}
	}

	golden := filepath.Join("testdata", "parse_njmon.golden")
	if *update {
		if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		t.Errorf("metrics differ from %s:\n%s", golden, got.String())
	}
	if strings.Contains(got.String(), "excluded") {
		t.Error("excluded host produced metrics")
	}
}

func TestClockDiff(t *testing.T) {
	if d := clockDiff("not a timestamp"); d != 0 {
		t.Errorf("clockDiff(invalid) = %v, want 0", d)
	}
	if d := clockDiff("2000-01-01T00:00:00"); d <= 0 {
		t.Errorf("clockDiff(past) = %v, want > 0", d)
	}
	if d := clockDiff("2999-01-01T00:00:00"); d <= 0 {
		t.Errorf("clockDiff(future) = %v, want > 0", d)
	}
}
