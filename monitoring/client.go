package monitoring

import (
	"context"
	"time"
)

// MetricType 表示指标类型
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"   // 计数器类型
	MetricTypeGauge     MetricType = "gauge"     // 仪表盘类型
	MetricTypeHistogram MetricType = "histogram" // 直方图类型
	MetricTypeSummary   MetricType = "summary"   // 摘要类型
)

// Metric 表示监控指标
type Metric struct {
	Name      string            // 指标名称
	Type      MetricType        // 指标类型
	Value     float64           // 指标值
	Labels    map[string]string // 标签
	Timestamp time.Time         // 时间戳
}

// MetricClient 指标操作接口
type MetricClient interface {
	// RecordMetric 记录指标
	RecordMetric(ctx context.Context, metric *Metric) error
	// GetMetrics 获取指标列表
	GetMetrics(ctx context.Context, name string, labels map[string]string) ([]*Metric, error)
	// GetMetricValue 获取指标值
	GetMetricValue(ctx context.Context, name string, labels map[string]string) (float64, error)
	// DeleteMetrics 删除指标
	DeleteMetrics(ctx context.Context, name string, labels map[string]string) error
}

// Alert 表示监控告警
type Alert struct {
	Name      string            // 告警名称
	Severity  string            // 严重程度
	Message   string            // 告警消息
	Labels    map[string]string // 标签
	StartTime time.Time         // 开始时间
	EndTime   *time.Time        // 结束时间
	Status    string            // 状态
}

// AlertClient 告警操作接口
type AlertClient interface {
	// CreateAlert 创建告警
	CreateAlert(ctx context.Context, alert *Alert) error
	// GetAlerts 获取告警列表
	GetAlerts(ctx context.Context, labels map[string]string) ([]*Alert, error)
	// UpdateAlert 更新告警
	UpdateAlert(ctx context.Context, alert *Alert) error
	// DeleteAlert 删除告警
	DeleteAlert(ctx context.Context, name string) error
}

// MonitoringClient 监控客户端接口，组合了指标和告警客户端
type MonitoringClient interface {
	Metrics() MetricClient // 指标客户端
	Alerts() AlertClient   // 告警客户端
}
