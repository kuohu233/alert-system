package evaluator

import (
	"fmt"
	"math/rand"
)

// Simulator 生成随机指标，以后可以换成真实的 Prometheus 查询
type Simulator struct{}

func NewSimulator() *Simulator { return &Simulator{} }

func (s *Simulator) Fetch(clusterID, metricType string) (float64, error) {
	switch metricType {
	case "cpu_usage", "memory_usage":
		return 30 + rand.Float64()*70, nil // 30 ~ 100
	case "disk_latency":
		return 1 + rand.Float64()*49, nil // 1 ~ 50 ms
	default:
		return 0, fmt.Errorf("unknown metric type %q", metricType)
	}
}
