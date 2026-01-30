package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/rhousand/go-system-monitor/database"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// MetricPoint represents a single point in time for system metrics
type MetricPoint struct {
	Timestamp time.Time    `json:"timestamp"`
	CPU       CPUStats     `json:"cpu"`
	Memory    MemoryStats  `json:"memory"`
	Storage   StorageStats `json:"storage"`
	Network   NetworkStats `json:"network"`
	DiskIO    DiskIOStats  `json:"disk_io"`
}

// Previous counters for rate calculation
type previousCounters struct {
	timestamp      time.Time
	netSent        uint64
	netRecv        uint64
	netPktSent     uint64
	netPktRecv     uint64
	diskRead       uint64
	diskWrite      uint64
	diskReadCnt    uint64
	diskWriteCnt   uint64
	initialized    bool
}

var prevCounters = previousCounters{
	timestamp:   time.Now(),
	initialized: false,
}

// MetricsHistory stores historical metrics in a ring buffer
type MetricsHistory struct {
	mu      sync.RWMutex
	points  []MetricPoint
	maxSize int
	index   int
}

// Global history instance (24 hours at 1 minute intervals = 1440 points)
var history = &MetricsHistory{
	points:  make([]MetricPoint, 0, 1440),
	maxSize: 1440,
}

// Add adds a new metric point to the history
func (h *MetricsHistory) Add(point MetricPoint) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.points) < h.maxSize {
		h.points = append(h.points, point)
	} else {
		h.points[h.index] = point
		h.index = (h.index + 1) % h.maxSize
	}
}

// GetAll returns all historical points in chronological order
func (h *MetricsHistory) GetAll() []MetricPoint {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.points) == 0 {
		return []MetricPoint{}
	}

	// If buffer is not full yet, return as-is
	if len(h.points) < h.maxSize {
		result := make([]MetricPoint, len(h.points))
		copy(result, h.points)
		return result
	}

	// Buffer is full, need to reorder from oldest to newest
	result := make([]MetricPoint, h.maxSize)
	copy(result, h.points[h.index:])
	copy(result[h.maxSize-h.index:], h.points[:h.index])
	return result
}

// GetLatest returns the most recent metric point
func (h *MetricsHistory) GetLatest() MetricPoint {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.points) == 0 {
		return MetricPoint{}
	}

	// Get the most recent point
	if len(h.points) < h.maxSize {
		return h.points[len(h.points)-1]
	}

	// Buffer is full, most recent is just before index
	latestIndex := (h.index - 1 + h.maxSize) % h.maxSize
	return h.points[latestIndex]
}

// GetLatestMetrics returns the latest collected metrics (exported for use in system.go)
func GetLatestMetrics() MetricPoint {
	// Try to get from database first
	dbMetric, err := database.GetLatestMetricData()
	if err != nil || dbMetric == nil {
		// Fall back to in-memory if database fails or is empty
		return history.GetLatest()
	}

	// Parse CPU usage JSON
	var cpuUsage []float64
	if err := json.Unmarshal([]byte(dbMetric.CPUUsageJSON), &cpuUsage); err != nil {
		log.Printf("Error parsing CPU usage JSON: %v", err)
		cpuUsage = []float64{}
	}

	return MetricPoint{
		Timestamp: dbMetric.Timestamp,
		CPU: CPUStats{
			CoreCount:    len(cpuUsage),
			UsagePercent: cpuUsage,
			LoadAverage:  dbMetric.CPULoadAvg,
		},
		Memory: MemoryStats{
			Total:       dbMetric.MemoryTotal,
			Available:   dbMetric.MemoryTotal - dbMetric.MemoryUsed,
			Used:        dbMetric.MemoryUsed,
			UsedPercent: dbMetric.MemoryUsedPercent,
		},
		Storage: StorageStats{
			Total:       dbMetric.StorageTotal,
			Free:        dbMetric.StorageTotal - dbMetric.StorageUsed,
			Used:        dbMetric.StorageUsed,
			UsedPercent: dbMetric.StorageUsedPercent,
			Path:        "/",
		},
		Network: NetworkStats{
			BytesSentPerSec:   dbMetric.NetworkBytesSentPerSec,
			BytesRecvPerSec:   dbMetric.NetworkBytesRecvPerSec,
			PacketsSentPerSec: dbMetric.NetworkPacketsSentPerSec,
			PacketsRecvPerSec: dbMetric.NetworkPacketsRecvPerSec,
		},
		DiskIO: DiskIOStats{
			ReadBytesPerSec:  dbMetric.DiskReadBytesPerSec,
			WriteBytesPerSec: dbMetric.DiskWriteBytesPerSec,
			ReadCountPerSec:  dbMetric.DiskReadCountPerSec,
			WriteCountPerSec: dbMetric.DiskWriteCountPerSec,
		},
	}
}

// collectMetrics collects current system metrics
func collectMetrics() MetricPoint {
	point := MetricPoint{
		Timestamp: time.Now(),
	}

	// CPU Stats
	cpuPercent, _ := cpu.Percent(0, true)
	var loadAvg float64
	if len(cpuPercent) > 0 {
		sum := 0.0
		for _, p := range cpuPercent {
			sum += p
		}
		loadAvg = sum / float64(len(cpuPercent))
	}

	point.CPU = CPUStats{
		CoreCount:    len(cpuPercent),
		UsagePercent: cpuPercent,
		LoadAverage:  loadAvg,
	}

	// Memory Stats
	memStats, err := mem.VirtualMemory()
	if err == nil {
		point.Memory = MemoryStats{
			Total:       memStats.Total,
			Available:   memStats.Available,
			Used:        memStats.Used,
			UsedPercent: memStats.UsedPercent,
		}
	}

	// Disk Stats
	diskStats, err := disk.Usage("/")
	if err == nil {
		point.Storage = StorageStats{
			Total:       diskStats.Total,
			Free:        diskStats.Free,
			Used:        diskStats.Used,
			UsedPercent: diskStats.UsedPercent,
			Path:        diskStats.Path,
		}
	}

	// Calculate time delta for rate calculations
	now := time.Now()
	timeDelta := now.Sub(prevCounters.timestamp).Seconds()
	if timeDelta == 0 {
		timeDelta = 1 // Avoid division by zero
	}

	// Network Stats (rate-based)
	netIOCounters, err := net.IOCounters(false)
	if err == nil && len(netIOCounters) > 0 {
		currentNet := netIOCounters[0]

		// Only calculate rates if we have initialized previous counters
		if prevCounters.initialized {
			// Calculate rates (bytes/packets per second)
			point.Network = NetworkStats{
				BytesSentPerSec:   float64(currentNet.BytesSent-prevCounters.netSent) / timeDelta,
				BytesRecvPerSec:   float64(currentNet.BytesRecv-prevCounters.netRecv) / timeDelta,
				PacketsSentPerSec: float64(currentNet.PacketsSent-prevCounters.netPktSent) / timeDelta,
				PacketsRecvPerSec: float64(currentNet.PacketsRecv-prevCounters.netPktRecv) / timeDelta,
			}
		}

		// Update previous counters
		prevCounters.netSent = currentNet.BytesSent
		prevCounters.netRecv = currentNet.BytesRecv
		prevCounters.netPktSent = currentNet.PacketsSent
		prevCounters.netPktRecv = currentNet.PacketsRecv
	}

	// Disk I/O Stats (rate-based)
	diskIOCounters, err := disk.IOCounters()
	if err == nil && len(diskIOCounters) > 0 {
		// Aggregate all disks
		var totalReadBytes, totalWriteBytes, totalReadCount, totalWriteCount uint64
		for _, d := range diskIOCounters {
			totalReadBytes += d.ReadBytes
			totalWriteBytes += d.WriteBytes
			totalReadCount += d.ReadCount
			totalWriteCount += d.WriteCount
		}

		// Only calculate rates if we have initialized previous counters
		if prevCounters.initialized {
			// Calculate rates
			point.DiskIO = DiskIOStats{
				ReadBytesPerSec:  float64(totalReadBytes-prevCounters.diskRead) / timeDelta,
				WriteBytesPerSec: float64(totalWriteBytes-prevCounters.diskWrite) / timeDelta,
				ReadCountPerSec:  float64(totalReadCount-prevCounters.diskReadCnt) / timeDelta,
				WriteCountPerSec: float64(totalWriteCount-prevCounters.diskWriteCnt) / timeDelta,
			}
		}

		// Update previous counters
		prevCounters.diskRead = totalReadBytes
		prevCounters.diskWrite = totalWriteBytes
		prevCounters.diskReadCnt = totalReadCount
		prevCounters.diskWriteCnt = totalWriteCount
	}

	// Mark as initialized and update timestamp
	prevCounters.initialized = true
	prevCounters.timestamp = now

	// Save to database (only if initialized to avoid saving zero rates)
	if prevCounters.initialized {
		cpuJSON, _ := json.Marshal(cpuPercent)
		metricData := &database.MetricData{
			Timestamp:                 point.Timestamp,
			CPUUsageJSON:              string(cpuJSON),
			CPULoadAvg:                loadAvg,
			MemoryTotal:               point.Memory.Total,
			MemoryUsed:                point.Memory.Used,
			MemoryUsedPercent:         point.Memory.UsedPercent,
			StorageTotal:              point.Storage.Total,
			StorageUsed:               point.Storage.Used,
			StorageUsedPercent:        point.Storage.UsedPercent,
			NetworkBytesSentPerSec:    point.Network.BytesSentPerSec,
			NetworkBytesRecvPerSec:    point.Network.BytesRecvPerSec,
			NetworkPacketsSentPerSec:  point.Network.PacketsSentPerSec,
			NetworkPacketsRecvPerSec:  point.Network.PacketsRecvPerSec,
			DiskReadBytesPerSec:       point.DiskIO.ReadBytesPerSec,
			DiskWriteBytesPerSec:      point.DiskIO.WriteBytesPerSec,
			DiskReadCountPerSec:       point.DiskIO.ReadCountPerSec,
			DiskWriteCountPerSec:      point.DiskIO.WriteCountPerSec,
		}
		if err := database.SaveMetricData(metricData); err != nil {
			log.Printf("Error saving metric data: %v", err)
		}
	}

	return point
}

// StartMetricsCollection starts the background goroutine to collect metrics
func StartMetricsCollection() {
	// First collection initializes counters (won't be saved to DB due to initialized flag)
	collectMetrics()

	// Wait a bit before starting regular collection to get accurate rates
	time.Sleep(2 * time.Second)

	// Start background collection every 60 seconds
	ticker := time.NewTicker(60 * time.Second)
	go func() {
		for range ticker.C {
			point := collectMetrics()
			history.Add(point)
		}
	}()

	// Start cleanup goroutine (runs every hour)
	cleanupTicker := time.NewTicker(1 * time.Hour)
	go func() {
		for range cleanupTicker.C {
			if err := database.CleanupOldMetricData(); err != nil {
				log.Printf("Error cleaning up old metric data: %v", err)
			}
		}
	}()
}

// GetSystemHistory returns historical system metrics
func GetSystemHistory(w http.ResponseWriter, r *http.Request) {
	// Retrieve metrics from database
	dbMetrics, err := database.GetMetricData()
	if err != nil {
		HandleError(w, NewInternalError("Failed to retrieve historical data from database", err))
		return
	}

	// Convert database metrics to MetricPoint format
	var points []MetricPoint
	for _, m := range dbMetrics {
		// Parse CPU usage JSON
		var cpuUsage []float64
		if err := json.Unmarshal([]byte(m.CPUUsageJSON), &cpuUsage); err != nil {
			log.Printf("Error parsing CPU usage JSON: %v", err)
			cpuUsage = []float64{}
		}

		point := MetricPoint{
			Timestamp: m.Timestamp,
			CPU: CPUStats{
				CoreCount:    len(cpuUsage),
				UsagePercent: cpuUsage,
				LoadAverage:  m.CPULoadAvg,
			},
			Memory: MemoryStats{
				Total:       m.MemoryTotal,
				Available:   m.MemoryTotal - m.MemoryUsed,
				Used:        m.MemoryUsed,
				UsedPercent: m.MemoryUsedPercent,
			},
			Storage: StorageStats{
				Total:       m.StorageTotal,
				Free:        m.StorageTotal - m.StorageUsed,
				Used:        m.StorageUsed,
				UsedPercent: m.StorageUsedPercent,
				Path:        "/",
			},
			Network: NetworkStats{
				BytesSentPerSec:   m.NetworkBytesSentPerSec,
				BytesRecvPerSec:   m.NetworkBytesRecvPerSec,
				PacketsSentPerSec: m.NetworkPacketsSentPerSec,
				PacketsRecvPerSec: m.NetworkPacketsRecvPerSec,
			},
			DiskIO: DiskIOStats{
				ReadBytesPerSec:  m.DiskReadBytesPerSec,
				WriteBytesPerSec: m.DiskWriteBytesPerSec,
				ReadCountPerSec:  m.DiskReadCountPerSec,
				WriteCountPerSec: m.DiskWriteCountPerSec,
			},
		}
		points = append(points, point)
	}

	SendSuccess(w, points)
}
