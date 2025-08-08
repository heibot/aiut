package assertions

import (
	"context"
	"testing"
	"time"

	"github.com/heibot/aiut/monitoring"
	"github.com/stretchr/testify/assert"
)

// MetricRecorded 检查指标是否记录了期望的值
func MetricRecorded(t *testing.T, client monitoring.MetricClient, name string, expectedValue float64, labels map[string]string) {
	t.Helper()

	value, err := client.GetMetricValue(context.Background(), name, labels)
	assert.NoError(t, err, "获取指标值失败")
	assert.Equal(t, expectedValue, value, "指标值不匹配")
}

// MetricExists 检查指标是否存在
func MetricExists(t *testing.T, client monitoring.MetricClient, name string, labels map[string]string) {
	t.Helper()

	metrics, err := client.GetMetrics(context.Background(), name, labels)
	assert.NoError(t, err, "获取指标失败")
	assert.NotEmpty(t, metrics, "指标未找到")
}

// MetricNotExists 检查指标是否不存在
func MetricNotExists(t *testing.T, client monitoring.MetricClient, name string, labels map[string]string) {
	t.Helper()

	metrics, err := client.GetMetrics(context.Background(), name, labels)
	if err != nil {
		// 如果发生错误，说明指标不存在
		return
	}
	assert.Empty(t, metrics, "指标不应该存在")
}

// MetricValueInRange 检查指标值是否在期望范围内
func MetricValueInRange(t *testing.T, client monitoring.MetricClient, name string, minValue, maxValue float64, labels map[string]string) {
	t.Helper()

	value, err := client.GetMetricValue(context.Background(), name, labels)
	assert.NoError(t, err, "获取指标值失败")
	assert.GreaterOrEqual(t, value, minValue, "指标值低于最小值")
	assert.LessOrEqual(t, value, maxValue, "指标值高于最大值")
}

// AlertFiring 检查告警是否处于触发状态
func AlertFiring(t *testing.T, client monitoring.AlertClient, name string, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")

	found := false
	for _, alert := range alerts {
		if alert.Name == name && alert.Status == "firing" {
			found = true
			break
		}
	}
	assert.True(t, found, "告警 %s 未触发", name)
}

// AlertResolved 检查告警是否已解决
func AlertResolved(t *testing.T, client monitoring.AlertClient, name string, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")

	found := false
	for _, alert := range alerts {
		if alert.Name == name && alert.Status == "resolved" {
			found = true
			break
		}
	}
	assert.True(t, found, "告警 %s 未解决", name)
}

// AlertNotExists 检查告警是否不存在
func AlertNotExists(t *testing.T, client monitoring.AlertClient, name string, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")

	for _, alert := range alerts {
		if alert.Name == name {
			t.Errorf("告警 %s 不应该存在", name)
			return
		}
	}
}

// AlertSeverity 检查告警是否具有期望的严重程度
func AlertSeverity(t *testing.T, client monitoring.AlertClient, name, expectedSeverity string, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")

	found := false
	for _, alert := range alerts {
		if alert.Name == name {
			assert.Equal(t, expectedSeverity, alert.Severity, "告警严重程度不匹配")
			found = true
			break
		}
	}
	assert.True(t, found, "告警 %s 未找到", name)
}

// MetricCount 检查指标数量是否匹配期望值
func MetricCount(t *testing.T, client monitoring.MetricClient, name string, expectedCount int, labels map[string]string) {
	t.Helper()

	metrics, err := client.GetMetrics(context.Background(), name, labels)
	assert.NoError(t, err, "获取指标失败")
	assert.Len(t, metrics, expectedCount, "指标数量不匹配")
}

// AlertCount 检查告警数量是否匹配期望值
func AlertCount(t *testing.T, client monitoring.AlertClient, expectedCount int, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")
	assert.Len(t, alerts, expectedCount, "告警数量不匹配")
}

// MetricRecent 检查指标是否在最近记录（在指定时间范围内）
func MetricRecent(t *testing.T, client monitoring.MetricClient, name string, within time.Duration, labels map[string]string) {
	t.Helper()

	metrics, err := client.GetMetrics(context.Background(), name, labels)
	assert.NoError(t, err, "获取指标失败")
	assert.NotEmpty(t, metrics, "未找到指标")

	latest := metrics[len(metrics)-1]
	timeDiff := time.Since(latest.Timestamp)
	assert.LessOrEqual(t, timeDiff, within, "指标太旧")
}

// AlertDuration 检查告警是否在期望的持续时间内触发
func AlertDuration(t *testing.T, client monitoring.AlertClient, name string, minDuration, maxDuration time.Duration, labels map[string]string) {
	t.Helper()

	alerts, err := client.GetAlerts(context.Background(), labels)
	assert.NoError(t, err, "获取告警失败")

	for _, alert := range alerts {
		if alert.Name == name && alert.Status == "firing" {
			duration := time.Since(alert.StartTime)
			assert.GreaterOrEqual(t, duration, minDuration, "告警持续时间太短")
			assert.LessOrEqual(t, duration, maxDuration, "告警持续时间太长")
			return
		}
	}
	t.Errorf("告警 %s 未找到或未触发", name)
}
