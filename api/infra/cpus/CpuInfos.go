package cpus

import (
	"time"

	"github.com/shirou/gopsutil/cpu"
)

func CpuP() float64 {
	percentages, err := cpu.Percent(time.Second, false)
	if err != nil {
		panic(err)
	}
	if len(percentages) == 0 {
		return 0
	}
	return percentages[0]
}

func CpuPerCore() []float64 {
	percentages, err := cpu.Percent(time.Second, true)
	if err != nil {
		panic(err)
	}
	return percentages
}
