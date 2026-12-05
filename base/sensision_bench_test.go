package base

import (
	"strconv"
	"testing"
	"time"
)

func benchGTSList(n int) GTSList {
	list := make(GTSList, 0, n)
	now := time.Unix(1700000000, 0)

	for i := 0; i < n; i++ {
		gts := NewGTSWithLabels("unpoller_device_cpu_utilization_ratio", Labels{
			"name": "switch-" + strconv.Itoa(i),
			"site": "default",
			"type": "usw",
		})
		gts.Values.Add(now, float64(i)/3)
		list = append(list, gts)
	}

	return list
}

func BenchmarkGTSList_Sensision(b *testing.B) {
	list := benchGTSList(5000)

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = list.Sensision()
	}
}
