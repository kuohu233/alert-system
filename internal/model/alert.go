package model

import "time"

// AlertRule 告警规则，用户配置的
type AlertRule struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	ClusterID  string    `json:"cluster_id"`
	MetricType string    `json:"metric_type"` // cpu_usage, disk_latency, memory_usage
	Threshold  float64   `json:"threshold"`   // 触发告警的阈值
	Duration   int       `json:"duration"`    // 持续多少秒才触发
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// AlertEvent 告警事件，触发后产生的
type AlertEvent struct {
	ID          string     `json:"id"`
	RuleID      string     `json:"rule_id"`
	ClusterID   string     `json:"cluster_id"`
	MetricType  string     `json:"metric_type"`
	MetricValue float64    `json:"metric_value"` // 触发时的实际值
	Threshold   float64    `json:"threshold"`
	Status      string     `json:"status"` // firing, resolved
	FiredAt     time.Time  `json:"fired_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

// DatabaseCluster 被监控的数据库集群
type DatabaseCluster struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"` // mysql, clickhouse, postgresql
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Enabled bool   `json:"enabled"`
}

// offset 分页
type EventQuery struct {
	RuleID    string
	ClusterID string
	Limit     int
	Offset    int
}

// APIResponse 统一的 API 返回格式
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SuccessResponse(data interface{}) APIResponse {
	return APIResponse{Code: 200, Message: "success", Data: data}
}

func ErrorResponse(code int, message string) APIResponse {
	return APIResponse{Code: code, Message: message, Data: nil}
}
