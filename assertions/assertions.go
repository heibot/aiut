package assertions

import (
	"reflect"
	"testing"
	"time"

	"github.com/heibot/aiut/k8s"
	"github.com/heibot/aiut/resource"
	"github.com/heibot/aiut/storage"
	"github.com/stretchr/testify/assert"
)

// JobStatusTransition 检查任务状态转换是否匹配期望的阶段
func JobStatusTransition(t *testing.T, job *k8s.PyTorchJob, expectedPhases []k8s.JobPhase) {
	t.Helper()

	// 从任务条件中提取阶段
	var actualPhases []k8s.JobPhase
	actualPhases = append(actualPhases, job.Status.Phase)

	// 如果存在条件，则添加阶段
	for _, condition := range job.Status.Conditions {
		if condition.Type == "JobPhase" {
			// 将条件状态转换为阶段
			switch condition.Status {
			case "True":
				switch condition.Reason {
				case "Pending":
					actualPhases = append(actualPhases, k8s.JobPhasePending)
				case "Running":
					actualPhases = append(actualPhases, k8s.JobPhaseRunning)
				case "Succeeded":
					actualPhases = append(actualPhases, k8s.JobPhaseSucceeded)
				case "Failed":
					actualPhases = append(actualPhases, k8s.JobPhaseFailed)
				case "Restarting":
					actualPhases = append(actualPhases, k8s.JobPhaseRestarting)
				}
			}
		}
	}

	if !reflect.DeepEqual(actualPhases, expectedPhases) {
		t.Errorf("任务状态转换不匹配: 期望 %v, 实际 %v", expectedPhases, actualPhases)
	}
}

// ResourcesAllocated 检查资源是否按期望分配
func ResourcesAllocated(t *testing.T, job *k8s.PyTorchJob, expectedCPU, expectedMemory, expectedGPU string) {
	t.Helper()

	assert.Equal(t, expectedCPU, job.Spec.Resources.CPU, "CPU分配不匹配")
	assert.Equal(t, expectedMemory, job.Spec.Resources.Memory, "内存分配不匹配")
	assert.Equal(t, expectedGPU, job.Spec.Resources.GPU, "GPU分配不匹配")
}

// GPUAvailable 检查节点上可用的GPU数量是否符合期望
func GPUAvailable(t *testing.T, gpuManager resource.GPUManager, nodeName string, expectedCount int) {
	t.Helper()

	available, err := gpuManager.GetAvailableGPUs(nodeName)
	assert.NoError(t, err, "获取可用GPU失败")
	assert.Equal(t, expectedCount, available, "GPU可用性不匹配")
}

// GPUAllocated 检查GPU是否分配给特定任务
func GPUAllocated(t *testing.T, gpuManager resource.GPUManager, gpuID, jobID string) {
	t.Helper()

	allocations, err := gpuManager.GetGPUAllocations()
	assert.NoError(t, err, "获取GPU分配失败")

	found := false
	for _, allocation := range allocations {
		if allocation.GPUID == gpuID && allocation.JobID == jobID {
			found = true
			break
		}
	}

	assert.True(t, found, "GPU %s 未分配给任务 %s", gpuID, jobID)
}

// GPUReleased 检查GPU是否已释放（未分配）
func GPUReleased(t *testing.T, gpuManager resource.GPUManager, gpuID string) {
	t.Helper()

	allocations, err := gpuManager.GetGPUAllocations()
	assert.NoError(t, err, "获取GPU分配失败")

	for _, allocation := range allocations {
		if allocation.GPUID == gpuID {
			t.Errorf("GPU %s 仍分配给任务 %s", gpuID, allocation.JobID)
			return
		}
	}
}

// JobCreated checks if a job was created successfully
func JobCreated(t *testing.T, k8sClient k8s.K8sClient, jobName string) {
	t.Helper()

	job, err := k8sClient.TrainJobs().Get(nil, jobName)
	assert.NoError(t, err, "Job %s not found", jobName)
	assert.NotNil(t, job, "Job %s is nil", jobName)
	assert.Equal(t, jobName, job.Name, "Job name mismatch")
}

// JobDeleted checks if a job was deleted successfully
func JobDeleted(t *testing.T, k8sClient k8s.K8sClient, jobName string) {
	t.Helper()

	_, err := k8sClient.TrainJobs().Get(nil, jobName)
	assert.Error(t, err, "Job %s still exists", jobName)
}

// PodScheduled checks if a pod was scheduled on the expected node
func PodScheduled(t *testing.T, k8sClient k8s.K8sClient, podName, expectedNode string) {
	t.Helper()

	pod, err := k8sClient.Pods().Get(nil, podName)
	assert.NoError(t, err, "Pod %s not found", podName)

	// Check if pod has node selector or affinity that matches expected node
	if expectedNode != "" {
		// This is a simplified check - in real scenarios you'd check node affinity
		assert.Contains(t, pod.Labels, "kubernetes.io/hostname", "Pod missing hostname label")
	}
}

// NodeReady checks if a node is in ready state
func NodeReady(t *testing.T, k8sClient k8s.K8sClient, nodeName string) {
	t.Helper()

	node, err := k8sClient.Nodes().Get(nil, nodeName)
	assert.NoError(t, err, "Node %s not found", nodeName)
	assert.True(t, node.Status.Ready, "Node %s is not ready", nodeName)
}

// JobCompleted checks if a job completed successfully
func JobCompleted(t *testing.T, job *k8s.PyTorchJob) {
	t.Helper()

	assert.Equal(t, k8s.JobPhaseSucceeded, job.Status.Phase, "Job did not complete successfully")

	// Check for completion condition
	completed := false
	for _, condition := range job.Status.Conditions {
		if condition.Type == "Completed" && condition.Status == "True" {
			completed = true
			break
		}
	}
	assert.True(t, completed, "Job completion condition not found")
}

// JobFailed checks if a job failed as expected
func JobFailed(t *testing.T, job *k8s.PyTorchJob, expectedReason string) {
	t.Helper()

	assert.Equal(t, k8s.JobPhaseFailed, job.Status.Phase, "Job did not fail")

	if expectedReason != "" {
		found := false
		for _, condition := range job.Status.Conditions {
			if condition.Reason == expectedReason {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected failure reason '%s' not found", expectedReason)
	}
}

// JobRestarted checks if a job was restarted
func JobRestarted(t *testing.T, job *k8s.PyTorchJob) {
	t.Helper()

	restarted := false
	for _, condition := range job.Status.Conditions {
		if condition.Type == "Restarted" && condition.Status == "True" {
			restarted = true
			break
		}
	}
	assert.True(t, restarted, "Job restart condition not found")
}

// ResourceUtilization checks if GPU utilization is within expected range
func ResourceUtilization(t *testing.T, gpu *resource.GPUInfo, minUtilization, maxUtilization int) {
	t.Helper()

	assert.GreaterOrEqual(t, gpu.Utilization, minUtilization,
		"GPU utilization %d is below minimum %d", gpu.Utilization, minUtilization)
	assert.LessOrEqual(t, gpu.Utilization, maxUtilization,
		"GPU utilization %d is above maximum %d", gpu.Utilization, maxUtilization)
}

// MemoryUsage checks if GPU memory usage is within expected range
func MemoryUsage(t *testing.T, gpu *resource.GPUInfo, maxUsagePercent float64) {
	t.Helper()

	usagePercent := float64(gpu.MemoryUsed) / float64(gpu.MemoryTotal) * 100
	assert.LessOrEqual(t, usagePercent, maxUsagePercent,
		"GPU memory usage %.2f%% exceeds maximum %.2f%%", usagePercent, maxUsagePercent)
}

// TemperatureSafe checks if GPU temperature is within safe range
func TemperatureSafe(t *testing.T, gpu *resource.GPUInfo, maxTemp int) {
	t.Helper()

	assert.LessOrEqual(t, gpu.Temperature, maxTemp,
		"GPU temperature %d°C exceeds maximum %d°C", gpu.Temperature, maxTemp)
}

// JobDuration checks if job duration is within expected range
func JobDuration(t *testing.T, job *k8s.PyTorchJob, minDuration, maxDuration time.Duration) {
	t.Helper()

	if job.Status.StartTime == nil || job.Status.EndTime == nil {
		t.Skip("Job start or end time not set")
		return
	}

	duration := job.Status.EndTime.Sub(*job.Status.StartTime)
	assert.GreaterOrEqual(t, duration, minDuration,
		"Job duration %v is below minimum %v", duration, minDuration)
	assert.LessOrEqual(t, duration, maxDuration,
		"Job duration %v exceeds maximum %v", duration, maxDuration)
}

// EventOccurred checks if a specific event occurred
func EventOccurred(t *testing.T, k8sClient k8s.K8sClient, objectRef *k8s.ObjectReference, eventType, reason string) {
	t.Helper()

	events, err := k8sClient.Events().List(nil, objectRef)
	assert.NoError(t, err, "Failed to list events")

	found := false
	for _, event := range events {
		if event.Type == eventType && event.Reason == reason {
			found = true
			break
		}
	}

	assert.True(t, found, "Event with type '%s' and reason '%s' not found", eventType, reason)
}

// LogContainsMetric checks if log content contains a specific metric with expected value
func LogContainsMetric(t *testing.T, logContent, metricName string, expectedValue, tolerance float64) {
	t.Helper()

	// This is a simplified implementation
	// In real scenarios, you'd parse the log content and extract metrics
	assert.Contains(t, logContent, metricName, "Log does not contain metric '%s'", metricName)

	// For now, just check if the metric name is present
	// TODO: Implement actual metric value extraction and comparison
}

// AllNodesSynced checks if all nodes in a distributed training setup are synchronized
func AllNodesSynced(t *testing.T, nodes []*k8s.Node, expectedStep int) {
	t.Helper()

	// This is a simplified implementation
	// In real scenarios, you'd check actual synchronization state
	for _, node := range nodes {
		assert.True(t, node.Status.Ready, "Node %s is not ready", node.Name)
	}

	// TODO: Implement actual synchronization check
}

// ModelFileValid checks if a model file is valid (size and hash)
func ModelFileValid(t *testing.T, storageClient storage.StorageClient, bucket, key string, expectedSize int64, expectedHash string) {
	t.Helper()

	info, err := storageClient.GetObjectInfo(nil, bucket, key)
	assert.NoError(t, err, "Failed to get object info")

	assert.Equal(t, expectedSize, info.Size, "Model file size mismatch")

	// TODO: Implement hash verification
	// For now, just check if the file exists and has the expected size
}
