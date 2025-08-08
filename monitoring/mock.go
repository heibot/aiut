package monitoring

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockMetricClient 实现MetricClient接口，用于测试
type MockMetricClient struct {
	mock.Mock
	metrics map[string][]*Metric // 指标存储
	mu      sync.RWMutex         // 读写锁
}

// NewMockMetricClient 创建新的Mock指标客户端
func NewMockMetricClient() *MockMetricClient {
	return &MockMetricClient{
		metrics: make(map[string][]*Metric),
	}
}

// RecordMetric 记录指标
func (m *MockMetricClient) RecordMetric(ctx context.Context, metric *Metric) error {
	args := m.Called(ctx, metric)

	if args.Get(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		key := metric.Name
		m.metrics[key] = append(m.metrics[key], metric)
	}

	return args.Error(0)
}

// GetMetrics 根据名称和标签获取指标列表
func (m *MockMetricClient) GetMetrics(ctx context.Context, name string, labels map[string]string) ([]*Metric, error) {
	args := m.Called(ctx, name, labels)

	if args.Get(0) != nil {
		return args.Get(0).([]*Metric), args.Error(1)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics, exists := m.metrics[name]
	if !exists {
		return nil, errors.New("指标未找到")
	}

	// 如果提供了标签，则进行过滤
	if len(labels) > 0 {
		var filtered []*Metric
		for _, metric := range metrics {
			match := true
			for k, v := range labels {
				if metric.Labels[k] != v {
					match = false
					break
				}
			}
			if match {
				filtered = append(filtered, metric)
			}
		}
		return filtered, nil
	}

	return metrics, nil
}

// GetMetricValue 获取指标的最新值
func (m *MockMetricClient) GetMetricValue(ctx context.Context, name string, labels map[string]string) (float64, error) {
	args := m.Called(ctx, name, labels)

	if args.Get(0) != nil {
		return args.Get(0).(float64), args.Error(1)
	}

	metrics, err := m.GetMetrics(ctx, name, labels)
	if err != nil {
		return 0, err
	}

	if len(metrics) == 0 {
		return 0, errors.New("未找到指标")
	}

	// 返回最新的指标值
	latest := metrics[len(metrics)-1]
	return latest.Value, nil
}

// DeleteMetrics 根据名称和标签删除指标
func (m *MockMetricClient) DeleteMetrics(ctx context.Context, name string, labels map[string]string) error {
	args := m.Called(ctx, name, labels)

	if args.Get(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		if len(labels) == 0 {
			delete(m.metrics, name)
		} else {
			// 过滤掉匹配标签的指标
			existing, exists := m.metrics[name]
			if exists {
				var filtered []*Metric
				for _, metric := range existing {
					match := true
					for k, v := range labels {
						if metric.Labels[k] != v {
							match = false
							break
						}
					}
					if !match {
						filtered = append(filtered, metric)
					}
				}
				m.metrics[name] = filtered
			}
		}
	}

	return args.Error(0)
}

// MockAlertClient 实现AlertClient接口，用于测试
type MockAlertClient struct {
	mock.Mock
	alerts map[string]*Alert // 告警存储
	mu     sync.RWMutex      // 读写锁
}

// NewMockAlertClient 创建新的Mock告警客户端
func NewMockAlertClient() *MockAlertClient {
	return &MockAlertClient{
		alerts: make(map[string]*Alert),
	}
}

// CreateAlert 创建新告警
func (m *MockAlertClient) CreateAlert(ctx context.Context, alert *Alert) error {
	args := m.Called(ctx, alert)

	if args.Get(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		m.alerts[alert.Name] = alert
	}

	return args.Error(0)
}

// GetAlerts 根据标签获取告警列表
func (m *MockAlertClient) GetAlerts(ctx context.Context, labels map[string]string) ([]*Alert, error) {
	args := m.Called(ctx, labels)

	if args.Get(0) != nil {
		return args.Get(0).([]*Alert), args.Error(1)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*Alert
	for _, alert := range m.alerts {
		if len(labels) == 0 {
			result = append(result, alert)
		} else {
			match := true
			for k, v := range labels {
				if alert.Labels[k] != v {
					match = false
					break
				}
			}
			if match {
				result = append(result, alert)
			}
		}
	}

	return result, nil
}

// UpdateAlert 更新现有告警
func (m *MockAlertClient) UpdateAlert(ctx context.Context, alert *Alert) error {
	args := m.Called(ctx, alert)

	if args.Get(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		if _, exists := m.alerts[alert.Name]; exists {
			m.alerts[alert.Name] = alert
		} else {
			return errors.New("告警未找到")
		}
	}

	return args.Error(0)
}

// DeleteAlert 根据名称删除告警
func (m *MockAlertClient) DeleteAlert(ctx context.Context, name string) error {
	args := m.Called(ctx, name)

	if args.Get(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		delete(m.alerts, name)
	}

	return args.Error(0)
}

// MockMonitoringClient 实现MonitoringClient接口，用于测试
type MockMonitoringClient struct {
	metricClient *MockMetricClient // 指标客户端
	alertClient  *MockAlertClient  // 告警客户端
}

// NewMockMonitoringClient 创建新的Mock监控客户端
func NewMockMonitoringClient() *MockMonitoringClient {
	return &MockMonitoringClient{
		metricClient: NewMockMetricClient(),
		alertClient:  NewMockAlertClient(),
	}
}

// Metrics 返回指标客户端
func (m *MockMonitoringClient) Metrics() MetricClient {
	return m.metricClient
}

// Alerts 返回告警客户端
func (m *MockMonitoringClient) Alerts() AlertClient {
	return m.alertClient
}

// 测试辅助方法

// AddMetric 为测试添加指标
func (m *MockMonitoringClient) AddMetric(name string, value float64, labels map[string]string) {
	metric := &Metric{
		Name:      name,
		Type:      MetricTypeGauge,
		Value:     value,
		Labels:    labels,
		Timestamp: time.Now(),
	}
	m.metricClient.RecordMetric(context.Background(), metric)
}

// AddAlert 为测试添加告警
func (m *MockMonitoringClient) AddAlert(name, severity, message string, labels map[string]string) {
	alert := &Alert{
		Name:      name,
		Severity:  severity,
		Message:   message,
		Labels:    labels,
		StartTime: time.Now(),
		Status:    "firing",
	}
	m.alertClient.CreateAlert(context.Background(), alert)
}
