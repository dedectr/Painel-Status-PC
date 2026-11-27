package disk

import "github.com/shirou/gopsutil/disk"

func DisckInfoTotalRaiz() uint64 {
	usage, err := disk.Usage("/")
	if err != nil {
		panic(err)
	}
	return usage.Used
}
