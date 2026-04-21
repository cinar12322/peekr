package modules

import (
	"github.com/shirou/gopsutil/v3/disk"
)

type DiskStats struct {
	Total       uint64
	Used        uint64
	UsedPercent float64
}

func GetDiskStats() DiskStats {
	usage, err := disk.Usage("/")
	if err != nil {
		return DiskStats{}
	}

	return DiskStats{
		Total:       usage.Total,
		Used:        usage.Used,
		UsedPercent: usage.UsedPercent,
	}
}
