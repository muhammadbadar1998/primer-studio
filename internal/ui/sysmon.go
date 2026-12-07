package ui

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// sampleSystem refreshes the process CPU/RSS and host load/memory readouts.
// /proc reads are Linux-only; other targets keep the runtime metrics.
func (a *App) sampleSystem(now time.Time) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	a.sysHeapMB = float64(mem.HeapAlloc) / (1024 * 1024)
	a.sysGoroutines = runtime.NumGoroutine()

	if data, err := os.ReadFile("/proc/self/stat"); err == nil {
		stat := string(data)
		if idx := strings.LastIndexByte(stat, ')'); idx >= 0 && idx+2 < len(stat) {
			fields := strings.Fields(stat[idx+2:])
			if len(fields) > 12 {
				utime, _ := strconv.ParseUint(fields[11], 10, 64)
				stime, _ := strconv.ParseUint(fields[12], 10, 64)
				ticks := utime + stime
				if !a.sysLastSample.IsZero() {
					elapsed := now.Sub(a.sysLastSample).Seconds()
					if elapsed > 0.1 {
						a.sysCPU = float64(ticks-a.sysLastCPUTicks) / 100.0 / elapsed * 100
						if a.sysCPU < 0 {
							a.sysCPU = 0
						}
					}
				}
				a.sysLastCPUTicks = ticks
			}
		}
	}
	if data, err := os.ReadFile("/proc/self/statm"); err == nil {
		if fields := strings.Fields(string(data)); len(fields) > 1 {
			if pages, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				a.sysRSSMB = float64(pages*uint64(os.Getpagesize())) / (1024 * 1024)
			}
		}
	}
	if data, err := os.ReadFile("/proc/loadavg"); err == nil {
		if fields := strings.Fields(string(data)); len(fields) > 0 {
			a.sysLoad, _ = strconv.ParseFloat(fields[0], 64)
		}
	}
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		total, available := 0.0, 0.0
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}
			switch parts[0] {
			case "MemTotal:":
				total, _ = strconv.ParseFloat(parts[1], 64)
			case "MemAvailable:":
				available, _ = strconv.ParseFloat(parts[1], 64)
			}
		}
		if total > 0 {
			a.sysMemPct = (total - available) / total * 100
		}
	}
	a.sysLastSample = now
}
