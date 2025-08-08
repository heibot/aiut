package examples

import (
	"context"
	"testing"
	"time"

	"github.com/heibot/aiut/assertions"
	"github.com/heibot/aiut/k8s"
	"github.com/heibot/aiut/resource"
	"github.com/heibot/aiut/scenarios"
	"github.com/stretchr/testify/assert"
)

// JobScheduler 表示用于测试的简单任务调度器
type JobScheduler struct {
	k8sClient  k8s.K8sClient
	gpuManager resource.GPUManager
}

// NewJobScheduler 创建新的任务调度器
func NewJobScheduler(k8sClient k8s.K8sClient, gpuManager resource.GPUManager) *JobScheduler {
	return &JobScheduler{
		k8sClient:  k8sClient,
		gpuManager: gpuManager,
	}
}

// CreateJob 创建训练任务
func (s *JobScheduler) CreateJob(ctx context.Context, job *k8s.PyTorchJob) error {
	// 检查GPU可用性
	available, err := s.gpuManager.GetAvailableGPUs("node-1")
	if err != nil {
		return err
	}

	if available < 1 {
		return assert.AnError
	}

	// 创建任务
	return s.k8sClient.TrainJobs().Create(ctx, job)
}

// TestJobScheduler_CreateJob 演示基础任务创建测试
func TestJobScheduler_CreateJob(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()

	// 向环境添加GPU
	gpu := scenarios.NewGPU("gpu-1").
		WithNode("node-1").
		WithStatus("available").
		Build()
	env.WithGPU(gpu)

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithGPUs("1").
		WithNamespace("default").
		Build()

	// 设置环境
	env.Setup()
	defer env.Cleanup()

	// 创建调度器
	scheduler := NewJobScheduler(env.K8sClient, env.GPUManager)

	// 测试任务创建
	err := scheduler.CreateJob(context.Background(), job)

	// 断言
	assert.NoError(t, err)
	assertions.JobCreated(t, env.K8sClient, "test-job")
	assertions.GPUAvailable(t, env.GPUManager, "node-1", 0) // GPU应该被分配
}

// TestJobScheduler_CreateJob_NoGPU 演示测试失败场景
func TestJobScheduler_CreateJob_NoGPU(t *testing.T) {
	// 设置没有GPU的测试环境
	env := scenarios.NewTestEnvironment()

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithGPUs("1").
		Build()

	// 设置环境
	env.Setup()
	defer env.Cleanup()

	// 创建调度器
	scheduler := NewJobScheduler(env.K8sClient, env.GPUManager)

	// 测试任务创建应该失败
	err := scheduler.CreateJob(context.Background(), job)

	// 断言
	assert.Error(t, err)
	assertions.GPUAvailable(t, env.GPUManager, "node-1", 0) // 没有可用的GPU
}

// TestJobScheduler_CreateJob_GPUAllocation 演示GPU分配测试
func TestJobScheduler_CreateJob_GPUAllocation(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()

	// 添加多个GPU
	gpu1 := scenarios.NewGPU("gpu-1").
		WithNode("node-1").
		WithStatus("available").
		Build()
	gpu2 := scenarios.NewGPU("gpu-2").
		WithNode("node-1").
		WithStatus("available").
		Build()

	env.WithGPU(gpu1).WithGPU(gpu2)

	// 创建测试任务
	job := scenarios.NewPyTorchJob("test-job").
		WithGPUs("1").
		Build()

	// 设置环境
	env.Setup()
	defer env.Cleanup()

	// 创建调度器
	scheduler := NewJobScheduler(env.K8sClient, env.GPUManager)

	// 测试任务创建
	err := scheduler.CreateJob(context.Background(), job)

	// 断言
	assert.NoError(t, err)
	assertions.GPUAvailable(t, env.GPUManager, "node-1", 1) // 一个GPU应该保持可用

	// 检查GPU是否被分配给任务
	allocations, err := env.GPUManager.GetGPUAllocations()
	assert.NoError(t, err)
	assert.Len(t, allocations, 1)
	assert.Equal(t, "test-job", allocations[0].JobID)
}

// TestJobStatusTransitions 演示测试任务状态流转
func TestJobStatusTransitions(t *testing.T) {
	// 创建具有状态流转的任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhasePending).
		WithCondition("JobPhase", "True", "Pending", "任务等待中").
		Build()

	// 模拟状态流转
	job.Status.Phase = k8s.JobPhaseRunning
	job.Status.Conditions = append(job.Status.Conditions, k8s.JobCondition{
		Type:    "JobPhase",
		Status:  "True",
		Reason:  "Running",
		Message: "任务运行中",
		Time:    time.Now(),
	})

	// 测试状态流转断言
	expectedPhases := []k8s.JobPhase{k8s.JobPhasePending, k8s.JobPhaseRunning}
	assertions.JobStatusTransition(t, job, expectedPhases)
}

// TestResourceAllocation 演示测试资源分配
func TestResourceAllocation(t *testing.T) {
	// 创建具有特定资源需求的任务
	job := scenarios.NewPyTorchJob("test-job").
		WithResources("4", "8Gi", "2").
		Build()

	// 测试资源分配断言
	assertions.ResourcesAllocated(t, job, "4", "8Gi", "2")
}

// TestGPUUtilization 演示测试GPU利用率
func TestGPUUtilization(t *testing.T) {
	// 创建具有利用率的GPU
	gpu := scenarios.NewGPU("gpu-1").
		WithUtilization(75).
		WithMemory(24*1024*1024*1024, 18*1024*1024*1024). // 24GB总量，18GB已使用
		WithTemperature(65).
		Build()

	// 测试利用率断言
	assertions.ResourceUtilization(t, gpu, 50, 100) // 应该在50-100%之间
	assertions.MemoryUsage(t, gpu, 80.0)            // 应该使用少于80%
	assertions.TemperatureSafe(t, gpu, 80)          // 应该低于80°C
}

// TestJobLifecycle 演示测试完整任务生命周期
func TestJobLifecycle(t *testing.T) {
	// 设置测试环境
	env := scenarios.NewTestEnvironment()

	// 添加GPU
	gpu := scenarios.NewGPU("gpu-1").
		WithNode("node-1").
		WithStatus("available").
		Build()
	env.WithGPU(gpu)

	// 创建任务
	job := scenarios.NewPyTorchJob("test-job").
		WithGPUs("1").
		Build()

	// 设置环境
	env.Setup()
	defer env.Cleanup()

	// 创建调度器
	scheduler := NewJobScheduler(env.K8sClient, env.GPUManager)

	// 测试任务创建
	err := scheduler.CreateJob(context.Background(), job)
	assert.NoError(t, err)

	// 模拟任务完成
	job.Status.Phase = k8s.JobPhaseSucceeded
	job.Status.Conditions = append(job.Status.Conditions, k8s.JobCondition{
		Type:    "Completed",
		Status:  "True",
		Reason:  "Succeeded",
		Message: "任务成功完成",
		Time:    time.Now(),
	})

	// 测试完成断言
	assertions.JobCompleted(t, job)

	// 测试GPU释放
	err = env.GPUManager.ReleaseGPU("gpu-1")
	assert.NoError(t, err)
	assertions.GPUReleased(t, env.GPUManager, "gpu-1")
}

// TestJobFailure 演示测试任务失败场景
func TestJobFailure(t *testing.T) {
	// 创建失败的任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhaseFailed).
		WithCondition("Failed", "True", "ResourceExhausted", "GPU内存不足").
		Build()

	// 测试失败断言
	assertions.JobFailed(t, job, "ResourceExhausted")
}

// TestJobRestart 演示测试任务重启场景
func TestJobRestart(t *testing.T) {
	// 创建被重启的任务
	job := scenarios.NewPyTorchJob("test-job").
		WithStatus(k8s.JobPhaseRestarting).
		WithCondition("Restarted", "True", "PodFailure", "Pod失败并被重启").
		Build()

	// 测试重启断言
	assertions.JobRestarted(t, job)
}
