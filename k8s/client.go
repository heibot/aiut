package k8s

import (
	"context"
	"time"
)

// JobPhase 表示训练任务的阶段
type JobPhase string

const (
	JobPhasePending    JobPhase = "Pending"    // 等待中
	JobPhaseRunning    JobPhase = "Running"    // 运行中
	JobPhaseSucceeded  JobPhase = "Succeeded"  // 成功完成
	JobPhaseFailed     JobPhase = "Failed"     // 失败
	JobPhaseRestarting JobPhase = "Restarting" // 重启中
)

// JobCondition 表示训练任务的条件
type JobCondition struct {
	Type    string    // 条件类型
	Status  string    // 状态
	Reason  string    // 原因
	Message string    // 消息
	Time    time.Time // 时间
}

// PyTorchJob 表示PyTorch训练任务
type PyTorchJob struct {
	Name      string   // 任务名称
	Namespace string   // 命名空间
	Spec      JobSpec  // 任务规格
	Status    JobStatus // 任务状态
}

// JobSpec 定义训练任务的规格
type JobSpec struct {
	Name                  string            // 任务名称
	Namespace             string            // 命名空间
	Replicas              int32             // 副本数
	Framework             string            // 框架 (pytorch, tensorflow等)
	Image                 string            // 容器镜像
	Command               []string          // 命令
	Args                  []string          // 参数
	Resources             ResourceRequirements // 资源需求
	EnvVars               map[string]string // 环境变量
	NodeSelector          map[string]string // 节点选择器
	RestartPolicy         string            // 重启策略
	BackoffLimit          *int32            // 退避限制
	ActiveDeadlineSeconds *int64            // 活动截止时间
}

// JobStatus 表示训练任务的状态
type JobStatus struct {
	Phase      JobPhase       // 阶段
	Conditions []JobCondition // 条件列表
	StartTime  *time.Time     // 开始时间
	EndTime    *time.Time     // 结束时间
	Message    string         // 消息
}

// ResourceRequirements 定义Pod的资源需求
type ResourceRequirements struct {
	CPU    string // CPU需求
	Memory string // 内存需求
	GPU    string // GPU需求
}

// Pod 表示Kubernetes Pod
type Pod struct {
	Name      string            // Pod名称
	Namespace string            // 命名空间
	Status    PodStatus         // Pod状态
	Labels    map[string]string // 标签
}

// PodStatus 表示Pod的状态
type PodStatus struct {
	Phase     string     // 阶段
	Ready     bool       // 是否就绪
	Message   string     // 消息
	StartTime *time.Time // 开始时间
}

// Node 表示Kubernetes节点
type Node struct {
	Name   string            // 节点名称
	Status NodeStatus        // 节点状态
	Labels map[string]string // 标签
}

// NodeStatus 表示节点的状态
type NodeStatus struct {
	Ready   bool   // 是否就绪
	Message string // 消息
}

// Event 表示Kubernetes事件
type Event struct {
	Type      string // 事件类型
	Reason    string
	Message   string
	Timestamp time.Time
	ObjectRef ObjectReference
}

// ObjectReference references a Kubernetes object
type ObjectReference struct {
	Kind      string
	Name      string
	Namespace string
}

// TrainJobClient 训练任务操作接口
type TrainJobClient interface {
	Create(ctx context.Context, job *PyTorchJob) error      // 创建任务
	Get(ctx context.Context, name string) (*PyTorchJob, error) // 获取任务
	Update(ctx context.Context, job *PyTorchJob) error      // 更新任务
	UpdateStatus(ctx context.Context, job *PyTorchJob) error // 更新任务状态
	Delete(ctx context.Context, name string) error          // 删除任务
	List(ctx context.Context) ([]*PyTorchJob, error)        // 列出任务
	Watch(ctx context.Context) (<-chan *PyTorchJob, error)  // 监听任务变化
}

// PodClient Pod操作接口
type PodClient interface {
	Create(ctx context.Context, pod *Pod) error             // 创建Pod
	Get(ctx context.Context, name string) (*Pod, error)     // 获取Pod
	Update(ctx context.Context, pod *Pod) error             // 更新Pod
	Delete(ctx context.Context, name string) error          // 删除Pod
	List(ctx context.Context, labels map[string]string) ([]*Pod, error) // 列出Pod
	Watch(ctx context.Context) (<-chan *Pod, error)         // 监听Pod变化
}

// NodeClient 节点操作接口
type NodeClient interface {
	Get(ctx context.Context, name string) (*Node, error)    // 获取节点
	List(ctx context.Context) ([]*Node, error)              // 列出节点
	Update(ctx context.Context, node *Node) error           // 更新节点
	Watch(ctx context.Context) (<-chan *Node, error)        // 监听节点变化
}

// EventClient 事件操作接口
type EventClient interface {
	Create(ctx context.Context, event *Event) error         // 创建事件
	List(ctx context.Context, objectRef *ObjectReference) ([]*Event, error) // 列出事件
}

// K8sClient Kubernetes操作接口
type K8sClient interface {
	TrainJobs() TrainJobClient // 训练任务客户端
	Pods() PodClient           // Pod客户端
	Nodes() NodeClient         // 节点客户端
	Events() EventClient       // 事件客户端
	Namespace() string         // 获取命名空间
	SetNamespace(namespace string) // 设置命名空间
}
