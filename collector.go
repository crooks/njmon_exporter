package main

import (
	"strings"

	"github.com/Masterminds/log-go"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	aixServicePack *prometheus.GaugeVec
	aixTechLevel   *prometheus.GaugeVec
	aixVersion     *prometheus.GaugeVec
	clockDrift     *prometheus.GaugeVec
	cpuLogIdle     *prometheus.GaugeVec
	cpuLogSys      *prometheus.GaugeVec
	cpuLogUser     *prometheus.GaugeVec
	cpuLogWait     *prometheus.GaugeVec
	cpuMHz         *prometheus.GaugeVec
	cpuNumActive   *prometheus.GaugeVec
	cpuNumConf     *prometheus.GaugeVec
	cpuPhysMax     *prometheus.GaugeVec
	cpuPhysOnline  *prometheus.GaugeVec
	cpuTotIdle     *prometheus.GaugeVec
	cpuTotKern     *prometheus.GaugeVec
	cpuTotUser     *prometheus.GaugeVec
	cpuTotWait     *prometheus.GaugeVec
	cpuVirtDesired *prometheus.GaugeVec
	cpuVirtMax     *prometheus.GaugeVec
	cpuVirtMin     *prometheus.GaugeVec
	cpuVirtOnline  *prometheus.GaugeVec
	diskBlockSize  *prometheus.GaugeVec
	diskBusy       *prometheus.GaugeVec
	diskFree       *prometheus.GaugeVec
	diskRead       *prometheus.GaugeVec
	diskSize       *prometheus.GaugeVec
	diskWrite      *prometheus.GaugeVec
	filesystemFree *prometheus.GaugeVec
	filesystemSize *prometheus.GaugeVec
	hostUp         *prometheus.GaugeVec
	loadAvg1       *prometheus.GaugeVec
	loadAvg5       *prometheus.GaugeVec
	loadAvg15      *prometheus.GaugeVec
	memDesired     *prometheus.GaugeVec
	memMax         *prometheus.GaugeVec
	memMin         *prometheus.GaugeVec
	memOnline      *prometheus.GaugeVec
	memPageFaults  *prometheus.GaugeVec
	memPageIns     *prometheus.GaugeVec
	memPageOuts    *prometheus.GaugeVec
	memPgspFree    *prometheus.GaugeVec
	memPgspRsvd    *prometheus.GaugeVec
	memPgspTotal   *prometheus.GaugeVec
	memRealFree    *prometheus.GaugeVec
	memRealInUse   *prometheus.GaugeVec
	memRealPinned  *prometheus.GaugeVec
	memRealProcess *prometheus.GaugeVec
	memRealSystem  *prometheus.GaugeVec
	memRealTotal   *prometheus.GaugeVec
	memRealUser    *prometheus.GaugeVec
	netBpsRx       *prometheus.GaugeVec
	netBpsTx       *prometheus.GaugeVec
	netPktRxDrp    *prometheus.GaugeVec
	netPktRx       *prometheus.GaugeVec
	netPktTxDrp    *prometheus.GaugeVec
	netPktTx       *prometheus.GaugeVec
	systemUptime   *prometheus.GaugeVec
)

// initCollectors creates and registers all the njmon Prometheus gauges.  Every gauge is labelled with the hostname
// ("instance") and the configured instance label, plus any extra labels specific to that gauge.
func initCollectors() {
	defaultLabels := []string{"instance", cfg.InstanceLabel.Name}
	log.Debugf("Default labels: %v", strings.Join(defaultLabels, ","))

	// gauge creates a GaugeVec with the default labels plus any extras, and registers it.
	gauge := func(name, help string, extraLabels ...string) *prometheus.GaugeVec {
		labels := append(append([]string{}, defaultLabels...), extraLabels...)
		g := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: name, Help: help}, labels)
		prometheus.MustRegister(g)
		return g
	}

	// Host status
	hostUp = gauge("up", "Returns 0 if a known host has stopped submitting metrics")
	clockDrift = gauge("njmon_clock_drift", "Difference between remote UTC and local UTC in seconds")
	systemUptime = gauge("njmon_system_uptime", "System uptime in seconds")

	// AIX
	aixVersion = gauge("njmon_aix_version", "AIX version number")
	aixTechLevel = gauge("njmon_aix_techlevel", "AIX technology level")
	aixServicePack = gauge("njmon_aix_servicepack", "AIX service pack number")

	// CPU details
	cpuNumActive = gauge("njmon_cpu_details_active", "Number of active CPUs")
	cpuNumConf = gauge("njmon_cpu_details_configured", "Number of configured CPUs")
	cpuMHz = gauge("njmon_cpu_details_mhz", "CPU speed in MHz")

	// CPU utilization
	cpuTotIdle = gauge("njmon_cpu_total_idle", "Percentage of CPU cycles spent idle")
	cpuTotKern = gauge("njmon_cpu_total_kern", "Percentage of CPU cycles spent on kernel")
	cpuTotUser = gauge("njmon_cpu_total_user", "Percentage of CPU cycles spent on user")
	cpuTotWait = gauge("njmon_cpu_total_wait", "Percentage of CPU cycles spent waiting")

	// CPU logical
	cpuLogIdle = gauge("njmon_cpu_logical_idle", "Percentage of logical CPU cycles spent idle", "cpu")
	cpuLogSys = gauge("njmon_cpu_logical_sys", "Percentage of logical CPU cycles spent on sys", "cpu")
	cpuLogUser = gauge("njmon_cpu_logical_user", "Percentage of logical CPU cycles spent on user", "cpu")
	cpuLogWait = gauge("njmon_cpu_logical_wait", "Percentage of logical CPU cycles spent waiting", "cpu")

	// CPU physical
	cpuPhysMax = gauge("njmon_cpu_physical_max", "Number of physical CPUs installed")
	cpuPhysOnline = gauge("njmon_cpu_physical_online", "Number of physical CPUs online")

	// CPU virtual
	cpuVirtMin = gauge("njmon_cpu_virtual_min", "Minimum number of virtual CPUs in the LPAR")
	cpuVirtMax = gauge("njmon_cpu_virtual_max", "Maximum number of virtual CPUs in the LPAR")
	cpuVirtDesired = gauge("njmon_cpu_virtual_desired", "Desired number of virtual CPUs in the LPAR")
	cpuVirtOnline = gauge("njmon_cpu_virtual_online", "Online number of virtual CPUs in the LPAR")

	// CPU load average
	loadAvg1 = gauge("njmon_load1", "1m load average")
	loadAvg5 = gauge("njmon_load5", "5m load average")
	loadAvg15 = gauge("njmon_load15", "15m load average")

	// Disks
	diskBlockSize = gauge("njmon_disk_blocksize_bytes", "Blocksize of the disk in Bytes", "device", "vg")
	diskBusy = gauge("njmon_disk_busy_per_second", "Percent of time the disk is busy", "device", "vg")
	diskFree = gauge("njmon_disk_free_bytes", "Free space on the disk in Bytes", "device", "vg")
	diskRead = gauge("njmon_disk_read_bytes_per_second", "Read Bytes per Second", "device", "vg")
	diskSize = gauge("njmon_disk_size_bytes", "Capacity of the disk in Bytes", "device", "vg")
	diskWrite = gauge("njmon_disk_write_bytes_per_second", "Write Bytes per Second", "device", "vg")

	// Filesystems
	filesystemSize = gauge("njmon_filesystem_size", "Size of the filesystem in Bytes", "device", "mountpoint")
	filesystemFree = gauge("njmon_filesystem_free", "Available filesystem space in Bytes", "device", "mountpoint")

	// Memory
	memDesired = gauge("njmon_mem_desired", "Desired memory allocated in Bytes")
	memMax = gauge("njmon_mem_max", "Memory maximum that can be allocated in Bytes")
	memMin = gauge("njmon_mem_min", "Minimum maximum that can be allocated in Bytes")
	memOnline = gauge("njmon_mem_online", "Memory allocated to the system in Bytes")
	memPgspFree = gauge("njmon_mem_pgsp_free", "Memory pagespace free in Bytes")
	memPgspRsvd = gauge("njmon_mem_pgsp_rsvd", "Memory pagespace reserved in Bytes")
	memPgspTotal = gauge("njmon_mem_pgsp_total", "Memory pagespace total in Bytes")
	memRealFree = gauge("njmon_mem_real_free", "Memory real free in Bytes")
	memRealInUse = gauge("njmon_mem_real_inuse", "Memory real in-use in Bytes")
	memRealPinned = gauge("njmon_mem_real_pinned", "Memory real pinned in Bytes")
	memRealProcess = gauge("njmon_mem_real_process", "Memory real process in Bytes")
	memRealSystem = gauge("njmon_mem_real_system", "Memory real system in Bytes")
	memRealTotal = gauge("njmon_mem_real_total", "Memory real total in Bytes")
	memRealUser = gauge("njmon_mem_real_user", "Memory real user in Bytes")

	// Memory paging
	memPageFaults = gauge("njmon_mem_page_faults", "Number of page faults", "psize")
	memPageIns = gauge("njmon_mem_page_ins", "Number of pages paged in", "psize")
	memPageOuts = gauge("njmon_mem_page_outs", "Number of pages paged out", "psize")

	// Network
	netPktRx = gauge("njmon_net_pkt_rx_total", "Network packet receive rate", "interface")
	netPktRxDrp = gauge("njmon_net_pkt_rx_drop", "Network total RX packets dropped", "interface")
	netPktTx = gauge("njmon_net_pkt_tx_total", "Network packet transmit rate", "interface")
	netPktTxDrp = gauge("njmon_net_pkt_tx_drop", "Network total TX packets dropped", "interface")
	netBpsRx = gauge("njmon_net_bps_rx", "Network bytes/s receive rate", "interface")
	netBpsTx = gauge("njmon_net_bps_tx", "Network bytes/s transmit rate", "interface")
}
