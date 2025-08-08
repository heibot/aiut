package examples

import (
	"context"
	"testing"
	"time"

	"github.com/heibot/aiut/assertions"
	"github.com/heibot/aiut/k8s"
	"github.com/heibot/aiut/monitoring"
	"github.com/heibot/aiut/resource"
	"github.com/heibot/aiut/scenarios"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MonitoringService 表示监控训练任务的服务
type MonitoringService struct {
	k8sClient        k8s.K8sClient
	gpuManager       resource.GPUManager
	monitoringClient monitoring.MonitoringClient
}

// NewMonitoringService 创建新的监控服务
func NewMonitoringService(k8sClient k8s.K8sClient, gpuManager resource.GPUManager, monitoringClient monitoring.MonitoringClient) *MonitoringService {
	return &MonitoringService{
		k8sClient:        k8sClient,
		gpuManager:       gpuManager,
		monitoringClient: monitoringClient,
	}
}

// MonitorJob 监控训练任务并记录指标
func (s *MonitoringService) MonitorJob(ctx context.Context, jobName string) error {
	// 获取任务状态
	job, err := s.k8sClient.TrainJobs().Get(ctx, jobName)
	if err != nil {
		return err
	}

	// 记录任务状态指标
	statusValue := 0.0
	switch job.Status.Phase {
	case k8s.JobPhaseRunning:
		statusValue = 1.0
	case k8s.JobPhaseSucceeded:
		statusValue = 2.0
	case k8s.JobPhaseFailed:
		statusValue = 3.0
	}

	err = s.monitoringClient.Metrics().RecordMetric(ctx, &monitoring.Metric{
		Name:      "job_status",
		Type:      monitoring.MetricTypeGauge,
		Value:     statusValue,
		Labels:    map[string]string{"job_name": jobName, "namespace": job.Namespace},
		Timestamp: time.Now(),
	})
	if err != nil {
		return err
	}

	// 监控GPU利用率 - 从所有节点获取GPU
	allGPUs := []*resource.GPUInfo{}
	nodes := []string{"node-1", "node-2", "node-3"} // 添加您的节点名称

	for _, nodeName := range nodes {
		gpus, err := s.gpuManager.ListGPUs(nodeName)
		if err != nil {
			continue // 如果节点不存在则跳过
		}
		allGPUs = append(allGPUs, gpus...)
	}

	for _, gpu := range allGPUs {
		err = s.monitoringClient.Metrics().RecordMetric(ctx, &monitoring.Metric{
			Name:      "gpu_utilization",
			Type:      monitoring.MetricTypeGauge,
			Value:     float64(gpu.Utilization),
			Labels:    map[string]string{"gpu_id": gpu.ID, "node": gpu.NodeName},
			Timestamp: time.Now(),
		})
		if err != nil {
			return err
		}

		// 检查高温告警
		if gpu.Temperature > 80 {
			err = s.monitoringClient.Alerts().CreateAlert(ctx, &monitoring.Alert{
				Name:      "high_gpu_temperature",
				Severity:  "warning",
				Message:   "GPU温度过高",
				Labels:    map[string]string{"gpu_id": gpu.ID, "node": gpu.NodeName},
				StartTime: time.Now(),
				Status:    "firing",
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// TestMonitoringService_MonitorJob 演示监控服务测试
func TestMonitoringService_MonitorJob(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()

	// 向环境添加GPU
	gpu := scenarios.NewGPU("gpu-1").
		WithNode("node-1").
		WithStatus("allocated").
		WithUtilization(85).
		WithTemperature(75).
		Build()
	env.WithGPU(gpu)

	// 创建监控客户端
	monitoringClient := monitoring.NewMockMonitoringClient()
	env.Setup()
	defer env.Cleanup()

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhaseRunning).
		Build()

	// Mock任务获取
	env.K8sClient.TrainJobs().(*k8s.MockTrainJobClient).
		On("Get", mock.Anything, "test-job").Return(job, nil)

	// 创建监控服务
	service := NewMonitoringService(env.K8sClient, env.GPUManager, monitoringClient)

	// 测试监控
	err := service.MonitorJob(context.Background(), "test-job")

	// 断言
	assert.NoError(t, err)
	assertions.MetricRecorded(t, monitoringClient.Metrics(), "job_status", 1.0, map[string]string{"job_name": "test-job"})
	assertions.MetricRecorded(t, monitoringClient.Metrics(), "gpu_utilization", 85.0, map[string]string{"gpu_id": "gpu-1"})
	assertions.AlertNotExists(t, monitoringClient.Alerts(), "high_gpu_temperature", map[string]string{"gpu_id": "gpu-1"})
}

// TestMonitoringService_HighTemperature 演示高温告警测试
func TestMonitoringService_HighTemperature(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()

	// 添加高温GPU
	gpu := scenarios.NewGPU("gpu-1").
		WithNode("node-1").
		WithStatus("allocated").
		WithUtilization(90).
		WithTemperature(85). // 高温
		Build()
	env.WithGPU(gpu)

	// 创建监控客户端
	monitoringClient := monitoring.NewMockMonitoringClient()
	env.Setup()
	defer env.Cleanup()

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhaseRunning).
		Build()

	// Mock任务获取
	env.K8sClient.TrainJobs().(*k8s.MockTrainJobClient).
		On("Get", mock.Anything, "test-job").Return(job, nil)

	// 创建监控服务
	service := NewMonitoringService(env.K8sClient, env.GPUManager, monitoringClient)

	// 测试监控
	err := service.MonitorJob(context.Background(), "test-job")

	// 断言
	assert.NoError(t, err)
	assertions.AlertFiring(t, monitoringClient.Alerts(), "high_gpu_temperature", map[string]string{"gpu_id": "gpu-1"})
	assertions.AlertSeverity(t, monitoringClient.Alerts(), "high_gpu_temperature", "warning", map[string]string{"gpu_id": "gpu-1"})
}

// TestMonitoringService_JobStatusTransitions 演示任务状态监控
func TestMonitoringService_JobStatusTransitions(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()
	monitoringClient := monitoring.NewMockMonitoringClient()
	env.Setup()
	defer env.Cleanup()

	// 创建监控服务
	service := NewMonitoringService(env.K8sClient, env.GPUManager, monitoringClient)

	// 测试不同的任务状态
	testCases := []struct {
		name          string
		jobPhase      k8s.JobPhase
		expectedValue float64
	}{
		{"pending", k8s.JobPhasePending, 0.0},
		{"running", k8s.JobPhaseRunning, 1.0},
		{"succeeded", k8s.JobPhaseSucceeded, 2.0},
		{"failed", k8s.JobPhaseFailed, 3.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建具有特定状态的任务
			job := scenarios.NewPyTorchJob("test-job").
				WithStatus(tc.jobPhase).
				Build()

			// Mock任务获取
			env.K8sClient.TrainJobs().(*k8s.MockTrainJobClient).
				On("Get", mock.Anything, "test-job").Return(job, nil)

			// 测试监控
			err := service.MonitorJob(context.Background(), "test-job")

			// 断言
			assert.NoError(t, err)
			assertions.MetricRecorded(t, monitoringClient.Metrics(), "job_status", tc.expectedValue, map[string]string{"job_name": "test-job"})
		})
	}
}

// TestMonitoringService_MetricHistory 演示指标历史测试
func TestMonitoringService_MetricHistory(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()
	monitoringClient := monitoring.NewMockMonitoringClient()
	env.Setup()
	defer env.Cleanup()

	// 创建监控服务
	service := NewMonitoringService(env.K8sClient, env.GPUManager, monitoringClient)

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhaseRunning).
		Build()

	// Mock任务获取
	env.K8sClient.TrainJobs().(*k8s.MockTrainJobClient).
		On("Get", mock.Anything, "test-job").Return(job, nil)

	// 多次监控任务
	for i := 0; i < 3; i++ {
		err := service.MonitorJob(context.Background(), "test-job")
		assert.NoError(t, err)
		time.Sleep(10 * time.Millisecond) // 调用之间的小延迟
	}

	// 断言
	assertions.MetricCount(t, monitoringClient.Metrics(), "job_status", 3, map[string]string{"job_name": "test-job"})
	assertions.MetricRecent(t, monitoringClient.Metrics(), "job_status", 1*time.Second, map[string]string{"job_name": "test-job"})
}
