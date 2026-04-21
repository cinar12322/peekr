package modules

import (
	"github.com/shirou/gopsutil/v3/mem"
)

type MemoryStats struct {
	Total       uint64
	Used        uint64
	UsedPercent float64
	SwapTotal   uint64
	SwapUsed    uint64
}

func GetMemoryStats() MemoryStats {
	v, err := mem.VirtualMemory()
	if err != nil {
		return MemoryStats{}
	}

	s, _ := mem.SwapMemory()

	return MemoryStats{
		Total:       v.Total,
		Used:        v.Used,
		UsedPercent: v.UsedPercent,
		SwapTotal:   s.Total,
		SwapUsed:    s.Used,
	}
}
