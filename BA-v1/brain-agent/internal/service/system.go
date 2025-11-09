package service

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

// SystemInfo holds static information about the system.
type SystemInfo struct {
	Hostname   string `json:"hostname"`
	OS         string `json:"os"`
	Platform   string `json:"platform"`
	Arch       string `json:"arch"`
	KernelVer  string `json:"kernelVer"`
	NumCPU     int    `json:"numCpu"`
	TotalMem   uint64 `json:"totalMem"`   // in bytes
	TotalDisk  uint64 `json:"totalDisk"`  // in bytes
}

// SystemMetrics holds dynamic, real-time metrics of the system.
type SystemMetrics struct {
	CPUUsage  float64 `json:"cpuUsage"`  // as a percentage (0.0 to 1.0)
	MemUsage  float64 `json:"memUsage"`  // as a percentage (0.0 to 1.0)
	DiskUsage float64 `json:"diskUsage"` // as a percentage (0.0 to 1.0)
}

// SystemService provides methods to get system information and metrics.
type SystemService struct{}

// NewSystemService creates a new SystemService.
func NewSystemService() *SystemService {
	return &SystemService{}
}

// GetSystemInfo retrieves static system information.
func (s *SystemService) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get host info: %w", err)
	}

	memInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get memory info: %w", err)
	}
	
	// For disk, we get the usage of the root partition "/"
	diskInfo, err := disk.UsageWithContext(ctx, "/")
	if err != nil {
		return nil, fmt.Errorf("failed to get disk info: %w", err)
	}
	
	// Number of logical CPUs
	cpuCount, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU count: %w", err)
	}

	info := &SystemInfo{
		Hostname:   hostInfo.Hostname,
		OS:         hostInfo.OS,
		Platform:   hostInfo.Platform,
		Arch:       runtime.GOARCH, // Using runtime for more reliable arch
		KernelVer:  hostInfo.KernelVersion,
		NumCPU:     cpuCount,
		TotalMem:   memInfo.Total,
		TotalDisk:  diskInfo.Total,
	}
	return info, nil
}

// GetSystemMetrics retrieves real-time system metrics.
func (s *SystemService) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	// CPU usage is calculated over a short interval for accuracy.
	cpuPercentages, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil || len(cpuPercentages) == 0 {
		return nil, fmt.Errorf("failed to get CPU usage: %w", err)
	}

	memInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get memory usage: %w", err)
	}
	
	diskInfo, err := disk.UsageWithContext(ctx, "/")
	if err != nil {
		return nil, fmt.Errorf("failed to get disk usage: %w", err)
	}
	
	metrics := &SystemMetrics{
		CPUUsage:  cpuPercentages[0] / 100.0, // convert from 0-100 to 0.0-1.0
		MemUsage:  memInfo.UsedPercent / 100.0,
		DiskUsage: diskInfo.UsedPercent / 100.0,
	}
	return metrics, nil
}
