package handlers

import (
	"net/http"
	"runtime"
	"sort"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

type SystemStats struct {
	CPU     CPUStats     `json:"cpu"`
	Memory  MemoryStats  `json:"memory"`
	Storage StorageStats `json:"storage"`
	Network NetworkStats `json:"network"`
	DiskIO  DiskIOStats  `json:"disk_io"`
}

type CPUStats struct {
	CoreCount     int       `json:"core_count"`
	UsagePercent  []float64 `json:"usage_percent"`
	LoadAverage   float64   `json:"load_average"`
}

type MemoryStats struct {
	Total       uint64  `json:"total"`
	Available   uint64  `json:"available"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type StorageStats struct {
	Total       uint64  `json:"total"`
	Free        uint64  `json:"free"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
	Path        string  `json:"path"`
}

type NetworkStats struct {
	BytesSentPerSec   float64 `json:"bytes_sent_per_sec"`
	BytesRecvPerSec   float64 `json:"bytes_recv_per_sec"`
	PacketsSentPerSec float64 `json:"packets_sent_per_sec"`
	PacketsRecvPerSec float64 `json:"packets_recv_per_sec"`
}

type DiskIOStats struct {
	ReadBytesPerSec  float64 `json:"read_bytes_per_sec"`
	WriteBytesPerSec float64 `json:"write_bytes_per_sec"`
	ReadCountPerSec  float64 `json:"read_count_per_sec"`
	WriteCountPerSec float64 `json:"write_count_per_sec"`
}

// GetSystemStats returns current system resource usage
func GetSystemStats(w http.ResponseWriter, r *http.Request) {
	// CPU Stats
	cpuPercent, err := cpu.Percent(0, true)
	if err != nil {
		cpuPercent = []float64{}
	}

	var loadAvg float64
	if len(cpuPercent) > 0 {
		sum := 0.0
		for _, p := range cpuPercent {
			sum += p
		}
		loadAvg = sum / float64(len(cpuPercent))
	}

	cpuStats := CPUStats{
		CoreCount:    runtime.NumCPU(),
		UsagePercent: cpuPercent,
		LoadAverage:  loadAvg,
	}

	// Memory Stats
	memStats, err := mem.VirtualMemory()
	if err != nil {
		HandleError(w, NewInternalError("Failed to get memory stats", err))
		return
	}

	memoryStats := MemoryStats{
		Total:       memStats.Total,
		Available:   memStats.Available,
		Used:        memStats.Used,
		UsedPercent: memStats.UsedPercent,
	}

	// Disk Stats (for root partition)
	diskStats, err := disk.Usage("/")
	if err != nil {
		HandleError(w, NewInternalError("Failed to get disk stats", err))
		return
	}

	storageStats := StorageStats{
		Total:       diskStats.Total,
		Free:        diskStats.Free,
		Used:        diskStats.Used,
		UsedPercent: diskStats.UsedPercent,
		Path:        diskStats.Path,
	}

	// Get latest metrics from history for network and disk I/O rates
	latestMetrics := GetLatestMetrics()

	stats := SystemStats{
		CPU:     cpuStats,
		Memory:  memoryStats,
		Storage: storageStats,
		Network: latestMetrics.Network,
		DiskIO:  latestMetrics.DiskIO,
	}

	SendSuccess(w, stats)
}

type ProcessInfo struct {
	PID         int32   `json:"pid"`
	Name        string  `json:"name"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryMB    float64 `json:"memory_mb"`
	MemoryPercent float64 `json:"memory_percent"`
	Username    string  `json:"username"`
}

// GetTopCPUProcesses returns top 10 processes by CPU usage
func GetTopCPUProcesses(w http.ResponseWriter, r *http.Request) {
	processes, err := process.Processes()
	if err != nil {
		HandleError(w, NewInternalError("Failed to get processes", err))
		return
	}

	var processInfos []ProcessInfo

	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			continue
		}

		cpuPercent, err := p.CPUPercent()
		if err != nil {
			cpuPercent = 0
		}

		memInfo, err := p.MemoryInfo()
		var memoryMB float64
		if err == nil && memInfo != nil {
			memoryMB = float64(memInfo.RSS) / (1024 * 1024)
		}

		memPercent, err := p.MemoryPercent()
		if err != nil {
			memPercent = 0
		}

		username, err := p.Username()
		if err != nil {
			username = "unknown"
		}

		processInfos = append(processInfos, ProcessInfo{
			PID:           p.Pid,
			Name:          name,
			CPUPercent:    cpuPercent,
			MemoryMB:      memoryMB,
			MemoryPercent: float64(memPercent),
			Username:      username,
		})
	}

	// Sort by CPU usage (descending)
	sort.Slice(processInfos, func(i, j int) bool {
		return processInfos[i].CPUPercent > processInfos[j].CPUPercent
	})

	// Get top 10
	topProcesses := processInfos
	if len(topProcesses) > 10 {
		topProcesses = topProcesses[:10]
	}

	SendSuccess(w, topProcesses)
}

// GetTopMemoryProcesses returns top 10 processes by memory usage
func GetTopMemoryProcesses(w http.ResponseWriter, r *http.Request) {
	processes, err := process.Processes()
	if err != nil {
		HandleError(w, NewInternalError("Failed to get processes", err))
		return
	}

	var processInfos []ProcessInfo

	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			continue
		}

		cpuPercent, err := p.CPUPercent()
		if err != nil {
			cpuPercent = 0
		}

		memInfo, err := p.MemoryInfo()
		var memoryMB float64
		if err == nil && memInfo != nil {
			memoryMB = float64(memInfo.RSS) / (1024 * 1024)
		}

		memPercent, err := p.MemoryPercent()
		if err != nil {
			memPercent = 0
		}

		username, err := p.Username()
		if err != nil {
			username = "unknown"
		}

		processInfos = append(processInfos, ProcessInfo{
			PID:           p.Pid,
			Name:          name,
			CPUPercent:    cpuPercent,
			MemoryMB:      memoryMB,
			MemoryPercent: float64(memPercent),
			Username:      username,
		})
	}

	// Sort by memory usage (descending)
	sort.Slice(processInfos, func(i, j int) bool {
		return processInfos[i].MemoryMB > processInfos[j].MemoryMB
	})

	// Get top 10
	topProcesses := processInfos
	if len(topProcesses) > 10 {
		topProcesses = topProcesses[:10]
	}

	SendSuccess(w, topProcesses)
}
