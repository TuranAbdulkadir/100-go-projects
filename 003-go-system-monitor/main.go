package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMonitor holds system information
type SystemMonitor struct {
	RefreshRate time.Duration
	mu          sync.Mutex
}

// CPUInfo contains CPU statistics
type CPUInfo struct {
	Model       string
	Cores       int
	UsagePercent float64
}

// MemoryInfo contains memory statistics
type MemoryInfo struct {
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

// DiskInfo contains disk statistics
type DiskInfo struct {
	Path        string
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

// NetworkInfo contains network statistics
type NetworkInfo struct {
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
}

// NewSystemMonitor creates a new system monitor
func NewSystemMonitor(refreshRate time.Duration) *SystemMonitor {
	return &SystemMonitor{
		RefreshRate: refreshRate,
	}
}

// GetCPUInfo retrieves CPU information
func (sm *SystemMonitor) GetCPUInfo() (*CPUInfo, error) {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		return nil, err
	}

	info, err := cpu.Info()
	if err != nil {
		return nil, err
	}

	model := "Unknown"
	if len(info) > 0 {
		model = info[0].ModelName
	}

	return &CPUInfo{
		Model:        model,
		Cores:        runtime.NumCPU(),
		UsagePercent: percent[0],
	}, nil
}

// GetMemoryInfo retrieves memory information
func (sm *SystemMonitor) GetMemoryInfo() (*MemoryInfo, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	return &MemoryInfo{
		Total:       v.Total,
		Used:        v.Used,
		Free:        v.Free,
		UsedPercent: v.UsedPercent,
	}, nil
}

// GetDiskInfo retrieves disk information
func (sm *SystemMonitor) GetDiskInfo(path string) (*DiskInfo, error) {
	usage, err := disk.Usage(path)
	if err != nil {
		return nil, err
	}

	return &DiskInfo{
		Path:        path,
		Total:       usage.Total,
		Used:        usage.Used,
		Free:        usage.Free,
		UsedPercent: usage.UsedPercent,
	}, nil
}

// GetNetworkInfo retrieves network information
func (sm *SystemMonitor) GetNetworkInfo() (*NetworkInfo, error) {
	counters, err := net.IOCounters(false)
	if err != nil {
		return nil, err
	}

	if len(counters) == 0 {
		return &NetworkInfo{}, nil
	}

	return &NetworkInfo{
		BytesSent:   counters[0].BytesSent,
		BytesRecv:   counters[0].BytesRecv,
		PacketsSent: counters[0].PacketsSent,
		PacketsRecv: counters[0].PacketsRecv,
	}, nil
}

// GetHostInfo retrieves host information
func (sm *SystemMonitor) GetHostInfo() (string, string, time.Duration, error) {
	info, err := host.Info()
	if err != nil {
		return "", "", 0, err
	}

	uptime := time.Duration(info.Uptime) * time.Second
	return info.Hostname, info.Platform + " " + info.PlatformVersion, uptime, nil
}

// FormatBytes converts bytes to human-readable format
func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// FormatDuration formats duration to human-readable format
func FormatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// ProgressBar creates a visual progress bar
func ProgressBar(percent float64, width int) string {
	filled := int(percent / 100 * float64(width))
	empty := width - filled
	
	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return bar
}

// GetColor returns ANSI color based on percentage
func GetColor(percent float64) string {
	switch {
	case percent < 50:
		return "\033[32m" // Green
	case percent < 75:
		return "\033[33m" // Yellow
	default:
		return "\033[31m" // Red
	}
}

// Reset returns ANSI reset code
func Reset() string {
	return "\033[0m"
}

// ClearScreen clears the terminal
func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func main() {
	monitor := NewSystemMonitor(time.Second)
	
	// Get initial network stats for delta calculation
	prevNet, _ := monitor.GetNetworkInfo()
	
	for {
		ClearScreen()
		
		// Header
		hostname, platform, uptime, _ := monitor.GetHostInfo()
		fmt.Println("╔══════════════════════════════════════════════════════════════╗")
		fmt.Println("║               🖥️  GO SYSTEM MONITOR                          ║")
		fmt.Println("╠══════════════════════════════════════════════════════════════╣")
		fmt.Printf("║  Host: %-20s Platform: %-20s ║\n", hostname, platform)
		fmt.Printf("║  Uptime: %-52s ║\n", FormatDuration(uptime))
		fmt.Println("╠══════════════════════════════════════════════════════════════╣")
		
		// CPU
		cpuInfo, err := monitor.GetCPUInfo()
		if err == nil {
			color := GetColor(cpuInfo.UsagePercent)
			fmt.Printf("║  🔲 CPU: %-52s ║\n", cpuInfo.Model[:min(52, len(cpuInfo.Model))])
			fmt.Printf("║     Cores: %-3d  Usage: %s%5.1f%% %s%-25s%s ║\n", 
				cpuInfo.Cores, color, cpuInfo.UsagePercent, 
				ProgressBar(cpuInfo.UsagePercent, 25), "", Reset())
		}
		
		fmt.Println("╠══════════════════════════════════════════════════════════════╣")
		
		// Memory
		memInfo, err := monitor.GetMemoryInfo()
		if err == nil {
			color := GetColor(memInfo.UsedPercent)
			fmt.Printf("║  💾 Memory:                                                  ║\n")
			fmt.Printf("║     Total: %-10s Used: %-10s Free: %-10s    ║\n",
				FormatBytes(memInfo.Total), FormatBytes(memInfo.Used), FormatBytes(memInfo.Free))
			fmt.Printf("║     Usage: %s%5.1f%% %s%-25s%s                  ║\n",
				color, memInfo.UsedPercent, ProgressBar(memInfo.UsedPercent, 25), "", Reset())
		}
		
		fmt.Println("╠══════════════════════════════════════════════════════════════╣")
		
		// Disk
		diskPath := "/"
		if runtime.GOOS == "windows" {
			diskPath = "C:"
		}
		diskInfo, err := monitor.GetDiskInfo(diskPath)
		if err == nil {
			color := GetColor(diskInfo.UsedPercent)
			fmt.Printf("║  📀 Disk (%s):                                               ║\n", diskPath)
			fmt.Printf("║     Total: %-10s Used: %-10s Free: %-10s    ║\n",
				FormatBytes(diskInfo.Total), FormatBytes(diskInfo.Used), FormatBytes(diskInfo.Free))
			fmt.Printf("║     Usage: %s%5.1f%% %s%-25s%s                  ║\n",
				color, diskInfo.UsedPercent, ProgressBar(diskInfo.UsedPercent, 25), "", Reset())
		}
		
		fmt.Println("╠══════════════════════════════════════════════════════════════╣")
		
		// Network
		netInfo, err := monitor.GetNetworkInfo()
		if err == nil {
			sentDelta := netInfo.BytesSent - prevNet.BytesSent
			recvDelta := netInfo.BytesRecv - prevNet.BytesRecv
			
			fmt.Printf("║  🌐 Network:                                                 ║\n")
			fmt.Printf("║     ↑ Sent: %-10s/s  Total: %-22s   ║\n",
				FormatBytes(sentDelta), FormatBytes(netInfo.BytesSent))
			fmt.Printf("║     ↓ Recv: %-10s/s  Total: %-22s   ║\n",
				FormatBytes(recvDelta), FormatBytes(netInfo.BytesRecv))
			
			prevNet = netInfo
		}
		
		fmt.Println("╚══════════════════════════════════════════════════════════════╝")
		fmt.Println("\n  Press Ctrl+C to exit")
		
		time.Sleep(monitor.RefreshRate)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
