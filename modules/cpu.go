package modules

import (
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
)

type CPUStats struct {
	Percent float64
	Temp    float64
	GPU     float64
}

func GetCPUStats() CPUStats {
	stats := CPUStats{}

	// CPU Percent
	p, err := cpu.Percent(time.Second, false)
	if err == nil && len(p) > 0 {
		stats.Percent = p[0]
	}

	// Temperature
	temps, err := host.SensorsTemperatures()
	if err == nil {
		for _, t := range temps {
			if strings.Contains(strings.ToLower(t.SensorKey), "package") || 
			   strings.Contains(strings.ToLower(t.SensorKey), "core") ||
			   strings.Contains(strings.ToLower(t.SensorKey), "cpu") {
				stats.Temp = t.Temperature
				break
			}
		}
	}

	// GPU (nvidia-smi)
	cmd := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu", "--format=csv,noheader,nounits")
	out, err := cmd.Output()
	if err == nil {
		val, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		if err == nil {
			stats.GPU = val
		}
	}

	return stats
}
