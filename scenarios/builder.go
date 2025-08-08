package scenarios

import (
	"time"

	"github.com/heibot/aiut/k8s"
	"github.com/heibot/aiut/resource"
	"github.com/heibot/aiut/storage"
)

// JobBuilder 提供流畅的API来构建训练任务
type JobBuilder struct {
	job *k8s.PyTorchJob
}

// NewPyTorchJob 创建新的PyTorch任务构建器
func NewPyTorchJob(name string) *JobBuilder {
	return &JobBuilder{
		job: &k8s.PyTorchJob{
			Name:      name,
			Namespace: "default",
			Spec: k8s.JobSpec{
				Name:      name,
				Namespace: "default",
				Replicas:  1,
				Framework: "pytorch",
				Image:     "pytorch/pytorch:latest",
				Command:   []string{"python"},
				Args:      []string{"train.py"},
				Resources: k8s.ResourceRequirements{
					CPU:    "4",
					Memory: "8Gi",
					GPU:    "1",
				},
				EnvVars:       make(map[string]string),
				NodeSelector:  make(map[string]string),
				RestartPolicy: "Never",
			},
			Status: k8s.JobStatus{
				Phase: k8s.JobPhasePending,
			},
		},
	}
}

// WithNamespace 设置命名空间
func (b *JobBuilder) WithNamespace(namespace string) *JobBuilder {
	b.job.Namespace = namespace
	b.job.Spec.Namespace = namespace
	return b
}

// WithReplicas 设置副本数量
func (b *JobBuilder) WithReplicas(replicas int32) *JobBuilder {
	b.job.Spec.Replicas = replicas
	return b
}

// WithImage 设置容器镜像
func (b *JobBuilder) WithImage(image string) *JobBuilder {
	b.job.Spec.Image = image
	return b
}

// WithCommand 设置命令
func (b *JobBuilder) WithCommand(command []string) *JobBuilder {
	b.job.Spec.Command = command
	return b
}

// WithArgs 设置参数
func (b *JobBuilder) WithArgs(args []string) *JobBuilder {
	b.job.Spec.Args = args
	return b
}

// WithResources 设置资源需求
func (b *JobBuilder) WithResources(cpu, memory, gpu string) *JobBuilder {
	b.job.Spec.Resources = k8s.ResourceRequirements{
		CPU:    cpu,
		Memory: memory,
		GPU:    gpu,
	}
	return b
}

// WithGPUs 设置GPU需求
func (b *JobBuilder) WithGPUs(gpuCount string) *JobBuilder {
	b.job.Spec.Resources.GPU = gpuCount
	return b
}

// WithEnvVar 添加环境变量
func (b *JobBuilder) WithEnvVar(key, value string) *JobBuilder {
	b.job.Spec.EnvVars[key] = value
	return b
}

// WithNodeSelector 添加节点选择器
func (b *JobBuilder) WithNodeSelector(key, value string) *JobBuilder {
	b.job.Spec.NodeSelector[key] = value
	return b
}

// WithStatus 设置任务状态
func (b *JobBuilder) WithStatus(phase k8s.JobPhase) *JobBuilder {
	b.job.Status.Phase = phase
	return b
}

// WithCondition 添加任务条件
func (b *JobBuilder) WithCondition(conditionType, status, reason, message string) *JobBuilder {
	condition := k8s.JobCondition{
		Type:    conditionType,
		Status:  status,
		Reason:  reason,
		Message: message,
		Time:    time.Now(),
	}
	b.job.Status.Conditions = append(b.job.Status.Conditions, condition)
	return b
}

// Build 返回构建的PyTorch任务
func (b *JobBuilder) Build() *k8s.PyTorchJob {
	return b.job
}

// GPUBuilder 提供流畅的API来构建GPU配置
type GPUBuilder struct {
	gpu *resource.GPUInfo
}

// NewGPU 创建新的GPU构建器
func NewGPU(id string) *GPUBuilder {
	return &GPUBuilder{
		gpu: &resource.GPUInfo{
			ID:            id,
			Name:          "NVIDIA GeForce RTX 4090",
			MemoryTotal:   24 * 1024 * 1024 * 1024, // 24GB
			MemoryUsed:    0,
			Utilization:   0,
			Temperature:   45,
			Power:         300,
			Status:        "available",
			NodeName:      "node-1",
			DriverVersion: "535.86.10",
		},
	}
}

// WithName 设置GPU名称
func (b *GPUBuilder) WithName(name string) *GPUBuilder {
	b.gpu.Name = name
	return b
}

// WithMemory 设置内存配置
func (b *GPUBuilder) WithMemory(total, used int64) *GPUBuilder {
	b.gpu.MemoryTotal = total
	b.gpu.MemoryUsed = used
	return b
}

// WithUtilization 设置GPU利用率
func (b *GPUBuilder) WithUtilization(utilization int) *GPUBuilder {
	b.gpu.Utilization = utilization
	return b
}

// WithTemperature 设置GPU温度
func (b *GPUBuilder) WithTemperature(temp int) *GPUBuilder {
	b.gpu.Temperature = temp
	return b
}

// WithPower 设置GPU功耗
func (b *GPUBuilder) WithPower(power int) *GPUBuilder {
	b.gpu.Power = power
	return b
}

// WithStatus 设置GPU状态
func (b *GPUBuilder) WithStatus(status string) *GPUBuilder {
	b.gpu.Status = status
	return b
}

// WithNode 设置节点名称
func (b *GPUBuilder) WithNode(nodeName string) *GPUBuilder {
	b.gpu.NodeName = nodeName
	return b
}

// WithDriver 设置驱动版本
func (b *GPUBuilder) WithDriver(driverVersion string) *GPUBuilder {
	b.gpu.DriverVersion = driverVersion
	return b
}

// Build 返回构建的GPU信息
func (b *GPUBuilder) Build() *resource.GPUInfo {
	return b.gpu
}

// NodeBuilder 提供流畅的API来构建节点配置
type NodeBuilder struct {
	node *k8s.Node
}

// NewNode 创建新的节点构建器
func NewNode(name string) *NodeBuilder {
	return &NodeBuilder{
		node: &k8s.Node{
			Name: name,
			Status: k8s.NodeStatus{
				Ready:   true,
				Message: "Node is ready",
			},
			Labels: make(map[string]string),
		},
	}
}

// WithLabel 添加标签
func (b *NodeBuilder) WithLabel(key, value string) *NodeBuilder {
	b.node.Labels[key] = value
	return b
}

// WithStatus 设置节点状态
func (b *NodeBuilder) WithStatus(ready bool, message string) *NodeBuilder {
	b.node.Status.Ready = ready
	b.node.Status.Message = message
	return b
}

// Build 返回构建的节点
func (b *NodeBuilder) Build() *k8s.Node {
	return b.node
}

// PodBuilder 提供流畅的API来构建Pod配置
type PodBuilder struct {
	pod *k8s.Pod
}

// NewPod 创建新的Pod构建器
func NewPod(name string) *PodBuilder {
	return &PodBuilder{
		pod: &k8s.Pod{
			Name:      name,
			Namespace: "default",
			Status: k8s.PodStatus{
				Phase:   "Pending",
				Ready:   false,
				Message: "Pod is pending",
			},
			Labels: make(map[string]string),
		},
	}
}

// WithNamespace 设置命名空间
func (b *PodBuilder) WithNamespace(namespace string) *PodBuilder {
	b.pod.Namespace = namespace
	return b
}

// WithLabel 添加标签
func (b *PodBuilder) WithLabel(key, value string) *PodBuilder {
	b.pod.Labels[key] = value
	return b
}

// WithStatus 设置Pod状态
func (b *PodBuilder) WithStatus(phase string, ready bool, message string) *PodBuilder {
	b.pod.Status.Phase = phase
	b.pod.Status.Ready = ready
	b.pod.Status.Message = message
	return b
}

// WithStartTime 设置开始时间
func (b *PodBuilder) WithStartTime(startTime time.Time) *PodBuilder {
	b.pod.Status.StartTime = &startTime
	return b
}

// Build 返回构建的Pod
func (b *PodBuilder) Build() *k8s.Pod {
	return b.pod
}

// TestEnvironment 表示完整的测试环境
type TestEnvironment struct {
	K8sClient     *k8s.MockK8sClient
	GPUManager    *resource.MockGPUManager
	StorageClient *storage.MockStorageClient
	Jobs          []*k8s.PyTorchJob
	Nodes         []*k8s.Node
	Pods          []*k8s.Pod
	GPUs          []*resource.GPUInfo
}

// NewTestEnvironment 创建新的测试环境
func NewTestEnvironment() *TestEnvironment {
	return &TestEnvironment{
		K8sClient:     k8s.NewMockK8sClient(),
		GPUManager:    resource.NewMockGPUManager(),
		StorageClient: storage.NewMockStorageClient(),
		Jobs:          make([]*k8s.PyTorchJob, 0),
		Nodes:         make([]*k8s.Node, 0),
		Pods:          make([]*k8s.Pod, 0),
		GPUs:          make([]*resource.GPUInfo, 0),
	}
}

// WithJob 向环境添加任务
func (e *TestEnvironment) WithJob(job *k8s.PyTorchJob) *TestEnvironment {
	e.Jobs = append(e.Jobs, job)
	return e
}

// WithNode 向环境添加节点
func (e *TestEnvironment) WithNode(node *k8s.Node) *TestEnvironment {
	e.Nodes = append(e.Nodes, node)
	return e
}

// WithPod 向环境添加Pod
func (e *TestEnvironment) WithPod(pod *k8s.Pod) *TestEnvironment {
	e.Pods = append(e.Pods, pod)
	return e
}

// WithGPU 向环境添加GPU
func (e *TestEnvironment) WithGPU(gpu *resource.GPUInfo) *TestEnvironment {
	e.GPUs = append(e.GPUs, gpu)
	e.GPUManager.AddGPU(gpu)
	return e
}

// Setup 配置测试环境
func (e *TestEnvironment) Setup() {
	// 设置节点
	for _, node := range e.Nodes {
		e.K8sClient.Nodes().(*k8s.MockNodeClient).AddNode(node)
	}

	// 设置Pod
	for _, pod := range e.Pods {
		e.K8sClient.Pods().(*k8s.MockPodClient).AddPod(pod)
	}

	// 设置任务
	for _, job := range e.Jobs {
		e.K8sClient.TrainJobs().(*k8s.MockTrainJobClient).AddJob(job)
	}
}

// Cleanup 清理测试环境
func (e *TestEnvironment) Cleanup() {
	// 重置所有Mock
	e.K8sClient = k8s.NewMockK8sClient()
	e.GPUManager = resource.NewMockGPUManager()
	e.StorageClient = storage.NewMockStorageClient()
	e.Jobs = make([]*k8s.PyTorchJob, 0)
	e.Nodes = make([]*k8s.Node, 0)
	e.Pods = make([]*k8s.Pod, 0)
	e.GPUs = make([]*resource.GPUInfo, 0)
}
