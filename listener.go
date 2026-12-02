package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"time"

	"github.com/Masterminds/log-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/tidwall/gjson"
)

const (
	mb   = float64(1048576)
	page = float64(4096)
)

// Unit conversions applied to raw njmon values before they're written to a metric.
func asIs(v float64) float64         { return v }
func mbToBytes(v float64) float64    { return v * mb }
func pagesToBytes(v float64) float64 { return v * page }

// pctToRatio expresses a percentage (0-100) as a ratio (0-1).
func pctToRatio(v float64) float64 { return v / 100 }

// gaugeField maps a field in the njmon JSON to the gauge it populates.
type gaugeField struct {
	gauge *prometheus.GaugeVec
	path  string
	conv  func(float64) float64
}

// setGauges reads each field from src, converts it and sets the corresponding gauge using the supplied labels.
func setGauges(src gjson.Result, fields []gaugeField, labels ...string) {
	for _, f := range fields {
		f.gauge.WithLabelValues(labels...).Set(f.conv(src.Get(f.path).Float()))
	}
}

// listener listens for connections from njmon.  It forks connHandle() for each connection.
func listener() {
	njmonListen := fmt.Sprintf("%s:%s", cfg.NJmon.Address, cfg.NJmon.Port)
	l, err := net.Listen("tcp", njmonListen)
	if err != nil {
		log.Fatalf("Unable to start njmon listener: %v", err)
	}
	defer l.Close()
	// hosts provides a means to populate a simple "up" metric to indicate if a
	// previously seen host has stopped submitting data.
	h := newHostInfoMap()
	go h.upTest()

	log.Infof("Listening for njmon connections on %s", njmonListen)
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Warnf("Unable to accept njmon connection: %v", err)
			continue
		}
		go h.connHandle(conn)
	}
}

// connHandle processes each incoming TCP connection.  It reads a byte string from the connection and, if it's deemed
// valid, hands it to the Prometheus metric parser.
func (h *hostInfoMap) connHandle(conn net.Conn) {
	defer conn.Close()
	remoteAddr, _, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		remoteAddr = conn.RemoteAddr().String()
	}
	log.Debugf("Processing connection from: %s", remoteAddr)
	conn.SetReadDeadline(time.Now().Add(time.Second * time.Duration(cfg.Thresholds.ConnectionTimeout)))
	b, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			log.Infof("%s: Connection timeout", remoteAddr)
		} else {
			log.Warnf("%s: Error reading njmon data: %v", remoteAddr, err)
		}
		return
	}
	log.Debugf("Read %d Bytes from %s", len(b), remoteAddr)
	h.parseNJmonJSON(gjson.ParseBytes(b))
}

// parseNJmonJSON takes a gjson result object and parses it into Prometheus metrics.
func (h *hostInfoMap) parseNJmonJSON(jp gjson.Result) {
	jvalue := jp.Get("identity.hostname")
	if !jvalue.Exists() {
		log.Warn("Unable to read hostname from njmon json")
		return
	}
	hostname := jvalue.String()
	log.Debugf("Extracted hostname=%s from njmon data", hostname)
	// Now we have a hostname, we can determine if it should be excluded.
	if exclude.Match(hostname) {
		log.Debugf("%s: Is excluded from processing", hostname)
		return
	}
	instanceLabel := h.registerHost(hostname)

	// Compare the local clock with the timestamp provided by njmon.  It's important to be aware that these two clocks
	// will not be perfectly aligned!  There is latency introduced between NJmon capturing a timestamp and
	// njmon_exporter comparing it to the local clock.  The purpose of this metric is to provide a means to generate
	// an alert if a timestamp is off by several seconds, not several milliseconds!
	driftSecs := clockDiff(jp.Get("timestamp.UTC").String())
	log.Debugf("%s: Clock difference=%f seconds", hostname, driftSecs)
	clockDrift.WithLabelValues(hostname, instanceLabel).Set(driftSecs)

	// Uptime has only minute level granularity but we convert it to seconds for metric consistency.
	uptimeSecs := jp.Get("uptime.days").Float()*24*60*60 +
		jp.Get("uptime.hours").Float()*60*60 +
		jp.Get("uptime.minutes").Float()*60
	systemUptime.WithLabelValues(hostname, instanceLabel).Set(uptimeSecs)

	hostMetrics(hostname, instanceLabel, jp)

	// Somewhere in the history of njmon, they changed the JSON section name by pluralising "logical"
	cpus := jp.Get("cpu_logical")
	if !cpus.Exists() {
		cpus = jp.Get("cpu_logicals")
	}
	cpuLogical(hostname, instanceLabel, cpus)
	disks(hostname, instanceLabel, jp.Get("disks"))
	filesystems(hostname, instanceLabel, jp.Get("filesystems"))
	netAdapters(hostname, instanceLabel, jp.Get("network_adapters"))
	memPages(hostname, instanceLabel, jp.Get("memory_page"))
}

// hostMetrics writes the metrics that occur once per host, labelled only by hostname and instance label.
func hostMetrics(hostname, instanceLabel string, jp gjson.Result) {
	setGauges(jp, []gaugeField{
		// server
		{aixVersion, "server.aix_version", asIs},
		{aixTechLevel, "server.aix_technology_level", asIs},
		{aixServicePack, "server.aix_service_pack", asIs},
		// config
		{memDesired, "config.mem_desired", mbToBytes},
		{memMax, "config.mem_max", mbToBytes},
		{memMin, "config.mem_min", mbToBytes},
		{memOnline, "config.mem_online", mbToBytes},
		{cpuPhysMax, "config.pcpu_max", asIs},
		{cpuPhysOnline, "config.pcpu_online", asIs},
		{cpuVirtDesired, "config.vcpus_desired", asIs},
		{cpuVirtMax, "config.vcpus_max", asIs},
		{cpuVirtMin, "config.vcpus_min", asIs},
		{cpuVirtOnline, "config.vcpus_online", asIs},
		// memory
		{memPgspFree, "memory.pgsp_free", pagesToBytes},
		{memPgspRsvd, "memory.pgsp_rsvd", pagesToBytes},
		{memPgspTotal, "memory.pgsp_total", pagesToBytes},
		{memRealFree, "memory.real_free", pagesToBytes},
		{memRealInUse, "memory.real_inuse", pagesToBytes},
		{memRealPinned, "memory.real_pinned", pagesToBytes},
		{memRealProcess, "memory.real_process", pagesToBytes},
		{memRealSystem, "memory.real_system", pagesToBytes},
		{memRealTotal, "memory.real_total", pagesToBytes},
		{memRealUser, "memory.real_user", pagesToBytes},
		// cpu_details
		{cpuNumActive, "cpu_details.cpus_active", asIs},
		{cpuNumConf, "cpu_details.cpus_configured", asIs},
		{cpuMHz, "cpu_details.mhz", asIs},
		// cpu_util
		{cpuTotIdle, "cpu_util.idle_pct", pctToRatio},
		{cpuTotKern, "cpu_util.kern_pct", pctToRatio},
		{cpuTotUser, "cpu_util.user_pct", pctToRatio},
		{cpuTotWait, "cpu_util.wait_pct", pctToRatio},
		// kernel
		{loadAvg1, "kernel.load_avg_1_min", asIs},
		{loadAvg5, "kernel.load_avg_5_min", asIs},
		{loadAvg15, "kernel.load_avg_15_min", asIs},
	}, hostname, instanceLabel)
}

// cpuLogical iterates over the content of the njmon cpu_logical data, writing a set of metrics for each logical CPU.
func cpuLogical(hostname, instanceLabel string, result gjson.Result) {
	fields := []gaugeField{
		{cpuLogIdle, "idle", pctToRatio},
		{cpuLogSys, "sys", pctToRatio},
		{cpuLogUser, "user", pctToRatio},
		{cpuLogWait, "wait", pctToRatio},
	}
	for cpuNum, f := range result.Map() {
		setGauges(f, fields, hostname, instanceLabel, cpuNum)
	}
}

// disks iterates over the content of the njmon disks data, writing a set of metrics for each disk.
func disks(hostname, instanceLabel string, result gjson.Result) {
	fields := []gaugeField{
		{diskBlockSize, "blocksize", asIs},
		{diskBusy, "busy", asIs},
		{diskFree, "free_mb", mbToBytes},
		{diskRead, "read_mbps", mbToBytes},
		{diskSize, "size_mb", mbToBytes},
		{diskWrite, "write_mbps", mbToBytes},
	}
	for device, f := range result.Map() {
		vg := f.Get("vg").String() // Volume Group
		setGauges(f, fields, hostname, instanceLabel, device, vg)
	}
}

// filesystems iterates over the content of the njmon filesystems data, writing a set of metrics for each filesystem.
func filesystems(hostname, instanceLabel string, result gjson.Result) {
	fields := []gaugeField{
		{filesystemSize, "size_mb", mbToBytes},
		{filesystemFree, "free_mb", mbToBytes},
	}
	for _, f := range result.Map() {
		device := f.Get("device").String()
		mount := f.Get("mount").String()
		log.Debugf("Processing filesystem: host=%s, device=%s, mount=%s", hostname, device, mount)
		setGauges(f, fields, hostname, instanceLabel, device, mount)
	}
}

// netAdapters iterates over the content of the njmon network_adapters data, writing a set of metrics for each
// interface.
func netAdapters(hostname, instanceLabel string, result gjson.Result) {
	// Undecided whether to use Bits or Bytes for network interfaces.  Bytes will do for now.
	// The dropped packet values are counters (only ever increasing) but are represented as Gauges as they don't
	// increase in known, linear increments.
	fields := []gaugeField{
		{netBpsRx, "rx_bytes", asIs},
		{netBpsTx, "tx_bytes", asIs},
		{netPktRx, "rx_packets", asIs},
		{netPktTx, "tx_packets", asIs},
		{netPktRxDrp, "rx_packets_dropped", asIs},
		{netPktTxDrp, "tx_packets_dropped", asIs},
	}
	for iface, f := range result.Map() {
		setGauges(f, fields, hostname, instanceLabel, iface)
	}
}

// memPages iterates through the njmon memory_page data, writing a set of metrics for each page size.
func memPages(hostname, instanceLabel string, result gjson.Result) {
	fields := []gaugeField{
		{memPageFaults, "pgexct", asIs},
		{memPageIns, "pgins", asIs},
		{memPageOuts, "pgouts", asIs},
	}
	for psize, f := range result.Map() {
		setGauges(f, fields, hostname, instanceLabel, psize)
	}
}

// clockDiff returns the absolute difference (in seconds) between a supplied UTC timestamp and the local clock.
// The difference will be skewed by the latency between njmon creating and the exporter receiving the metric. For
// alerting purposes, a difference of several seconds should be tolerated.
func clockDiff(timestamp string) float64 {
	t, err := time.Parse("2006-01-02T15:04:05", timestamp)
	if err != nil {
		log.Warnf("Cannot parse timestamp: %s", timestamp)
		// return 0 in the absence of anything more meaningful
		return 0
	}
	return math.Abs(time.Since(t).Seconds())
}
