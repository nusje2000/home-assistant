package system

import (
	"github.com/shirou/gopsutil/v4/mem"
)

func GetMemoryUsagePercentage() float64 {
	v, err := mem.VirtualMemory()
	if err != nil {
		return -1
	}

	return v.UsedPercent
}
