package ram

import "github.com/shirou/gopsutil/mem"

func RamInfoTotal() uint64 {
	v, err := mem.VirtualMemory()
	if err != nil {
		panic(err)
	}
	return v.Total
}

func RamInfoUsada() float64 {
	v, err := mem.VirtualMemory()
	if err != nil {
		panic(err)
	}
	return v.UsedPercent
}
