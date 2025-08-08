package k8s

import (
	"context"
	"fmt"
	"sync"

	"github.com/stretchr/testify/mock"
)

// MockTrainJobClient 是TrainJobClient的Mock实现
type MockTrainJobClient struct {
	mock.Mock
	jobs     map[string]*PyTorchJob // 任务映射
	mu       sync.RWMutex           // 读写锁
	watchers []chan *PyTorchJob     // 监听器列表
}

// NewMockTrainJobClient 创建新的Mock训练任务客户端
func NewMockTrainJobClient() *MockTrainJobClient {
	return &MockTrainJobClient{
		jobs: make(map[string]*PyTorchJob),
	}
}

// Create Mock任务创建
func (m *MockTrainJobClient) Create(ctx context.Context, job *PyTorchJob) error {
	args := m.Called(ctx, job)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.jobs[job.Name] = job
		m.notifyWatchers(job)
	}

	return args.Error(0)
}

// Get Mock任务获取
func (m *MockTrainJobClient) Get(ctx context.Context, name string) (*PyTorchJob, error) {
	args := m.Called(ctx, name)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		if job, exists := m.jobs[name]; exists {
			return job, nil
		}
		return nil, fmt.Errorf("任务 %s 未找到", name)
	}

	return nil, args.Error(1)
}

// Update Mock任务更新
func (m *MockTrainJobClient) Update(ctx context.Context, job *PyTorchJob) error {
	args := m.Called(ctx, job)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.jobs[job.Name] = job
		m.notifyWatchers(job)
	}

	return args.Error(0)
}

// UpdateStatus Mock任务状态更新
func (m *MockTrainJobClient) UpdateStatus(ctx context.Context, job *PyTorchJob) error {
	args := m.Called(ctx, job)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		if existing, exists := m.jobs[job.Name]; exists {
			existing.Status = job.Status
			m.notifyWatchers(existing)
		}
	}

	return args.Error(0)
}

// Delete Mock任务删除
func (m *MockTrainJobClient) Delete(ctx context.Context, name string) error {
	args := m.Called(ctx, name)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.jobs, name)
	}

	return args.Error(0)
}

// List mocks job listing
func (m *MockTrainJobClient) List(ctx context.Context) ([]*PyTorchJob, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		jobs := make([]*PyTorchJob, 0, len(m.jobs))
		for _, job := range m.jobs {
			jobs = append(jobs, job)
		}
		return jobs, nil
	}

	return nil, args.Error(1)
}

// Watch mocks job watching
func (m *MockTrainJobClient) Watch(ctx context.Context) (<-chan *PyTorchJob, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		ch := make(chan *PyTorchJob, 100)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.watchers = append(m.watchers, ch)

		// Send initial jobs
		go func() {
			for _, job := range m.jobs {
				select {
				case ch <- job:
				case <-ctx.Done():
					return
				}
			}
		}()

		return ch, nil
	}

	return nil, args.Error(1)
}

// notifyWatchers notifies all watchers of job changes
func (m *MockTrainJobClient) notifyWatchers(job *PyTorchJob) {
	for _, ch := range m.watchers {
		select {
		case ch <- job:
		default:
			// Channel is full, skip
		}
	}
}

// MockPodClient is a mock implementation of PodClient
type MockPodClient struct {
	mock.Mock
	pods     map[string]*Pod
	mu       sync.RWMutex
	watchers []chan *Pod
}

// NewMockPodClient creates a new mock pod client
func NewMockPodClient() *MockPodClient {
	return &MockPodClient{
		pods: make(map[string]*Pod),
	}
}

// Create mocks pod creation
func (m *MockPodClient) Create(ctx context.Context, pod *Pod) error {
	args := m.Called(ctx, pod)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.pods[pod.Name] = pod
		m.notifyWatchers(pod)
	}

	return args.Error(0)
}

// Get mocks pod retrieval
func (m *MockPodClient) Get(ctx context.Context, name string) (*Pod, error) {
	args := m.Called(ctx, name)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		if pod, exists := m.pods[name]; exists {
			return pod, nil
		}
		return nil, fmt.Errorf("pod %s not found", name)
	}

	return nil, args.Error(1)
}

// Update mocks pod update
func (m *MockPodClient) Update(ctx context.Context, pod *Pod) error {
	args := m.Called(ctx, pod)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.pods[pod.Name] = pod
		m.notifyWatchers(pod)
	}

	return args.Error(0)
}

// Delete mocks pod deletion
func (m *MockPodClient) Delete(ctx context.Context, name string) error {
	args := m.Called(ctx, name)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.pods, name)
	}

	return args.Error(0)
}

// List mocks pod listing
func (m *MockPodClient) List(ctx context.Context, labels map[string]string) ([]*Pod, error) {
	args := m.Called(ctx, labels)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		pods := make([]*Pod, 0, len(m.pods))
		for _, pod := range m.pods {
			// Simple label matching
			matches := true
			for k, v := range labels {
				if pod.Labels[k] != v {
					matches = false
					break
				}
			}
			if matches {
				pods = append(pods, pod)
			}
		}
		return pods, nil
	}

	return nil, args.Error(1)
}

// Watch mocks pod watching
func (m *MockPodClient) Watch(ctx context.Context) (<-chan *Pod, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		ch := make(chan *Pod, 100)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.watchers = append(m.watchers, ch)

		// Send initial pods
		go func() {
			for _, pod := range m.pods {
				select {
				case ch <- pod:
				case <-ctx.Done():
					return
				}
			}
		}()

		return ch, nil
	}

	return nil, args.Error(1)
}

// notifyWatchers notifies all watchers of pod changes
func (m *MockPodClient) notifyWatchers(pod *Pod) {
	for _, ch := range m.watchers {
		select {
		case ch <- pod:
		default:
			// Channel is full, skip
		}
	}
}

// MockK8sClient is a mock implementation of K8sClient
type MockK8sClient struct {
	mock.Mock
	trainJobs *MockTrainJobClient
	pods      *MockPodClient
	nodes     *MockNodeClient
	events    *MockEventClient
	namespace string
}

// NewMockK8sClient creates a new mock Kubernetes client
func NewMockK8sClient() *MockK8sClient {
	return &MockK8sClient{
		trainJobs: NewMockTrainJobClient(),
		pods:      NewMockPodClient(),
		nodes:     NewMockNodeClient(),
		events:    NewMockEventClient(),
		namespace: "default",
	}
}

// TrainJobs returns the mock train job client
func (m *MockK8sClient) TrainJobs() TrainJobClient {
	return m.trainJobs
}

// Pods returns the mock pod client
func (m *MockK8sClient) Pods() PodClient {
	return m.pods
}

// Nodes returns the mock node client
func (m *MockK8sClient) Nodes() NodeClient {
	return m.nodes
}

// Events returns the mock event client
func (m *MockK8sClient) Events() EventClient {
	return m.events
}

// Namespace returns the current namespace
func (m *MockK8sClient) Namespace() string {
	return m.namespace
}

// SetNamespace sets the namespace
func (m *MockK8sClient) SetNamespace(namespace string) {
	m.namespace = namespace
}

// MockNodeClient is a mock implementation of NodeClient
type MockNodeClient struct {
	mock.Mock
	nodes    map[string]*Node
	mu       sync.RWMutex
	watchers []chan *Node
}

// NewMockNodeClient creates a new mock node client
func NewMockNodeClient() *MockNodeClient {
	return &MockNodeClient{
		nodes: make(map[string]*Node),
	}
}

// Get mocks node retrieval
func (m *MockNodeClient) Get(ctx context.Context, name string) (*Node, error) {
	args := m.Called(ctx, name)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		if node, exists := m.nodes[name]; exists {
			return node, nil
		}
		return nil, fmt.Errorf("node %s not found", name)
	}

	return nil, args.Error(1)
}

// List mocks node listing
func (m *MockNodeClient) List(ctx context.Context) ([]*Node, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		nodes := make([]*Node, 0, len(m.nodes))
		for _, node := range m.nodes {
			nodes = append(nodes, node)
		}
		return nodes, nil
	}

	return nil, args.Error(1)
}

// Update mocks node update
func (m *MockNodeClient) Update(ctx context.Context, node *Node) error {
	args := m.Called(ctx, node)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.nodes[node.Name] = node
		m.notifyWatchers(node)
	}

	return args.Error(0)
}

// Watch mocks node watching
func (m *MockNodeClient) Watch(ctx context.Context) (<-chan *Node, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		ch := make(chan *Node, 100)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.watchers = append(m.watchers, ch)

		// Send initial nodes
		go func() {
			for _, node := range m.nodes {
				select {
				case ch <- node:
				case <-ctx.Done():
					return
				}
			}
		}()

		return ch, nil
	}

	return nil, args.Error(1)
}

// notifyWatchers notifies all watchers of node changes
func (m *MockNodeClient) notifyWatchers(node *Node) {
	for _, ch := range m.watchers {
		select {
		case ch <- node:
		default:
			// Channel is full, skip
		}
	}
}

// MockEventClient is a mock implementation of EventClient
type MockEventClient struct {
	mock.Mock
	events map[string][]*Event
	mu     sync.RWMutex
}

// NewMockEventClient creates a new mock event client
func NewMockEventClient() *MockEventClient {
	return &MockEventClient{
		events: make(map[string][]*Event),
	}
}

// Create mocks event creation
func (m *MockEventClient) Create(ctx context.Context, event *Event) error {
	args := m.Called(ctx, event)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		key := fmt.Sprintf("%s/%s", event.ObjectRef.Namespace, event.ObjectRef.Name)
		m.events[key] = append(m.events[key], event)
	}

	return args.Error(0)
}

// List mocks event listing
func (m *MockEventClient) List(ctx context.Context, objectRef *ObjectReference) ([]*Event, error) {
	args := m.Called(ctx, objectRef)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		key := fmt.Sprintf("%s/%s", objectRef.Namespace, objectRef.Name)
		if events, exists := m.events[key]; exists {
			return events, nil
		}
		return []*Event{}, nil
	}

	return nil, args.Error(1)
}

// AddNode adds a node to the mock node client for testing
func (m *MockNodeClient) AddNode(node *Node) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes[node.Name] = node
}

// AddPod adds a pod to the mock pod client for testing
func (m *MockPodClient) AddPod(pod *Pod) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pods[pod.Name] = pod
}

// AddJob adds a job to the mock train job client for testing
func (m *MockTrainJobClient) AddJob(job *PyTorchJob) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[job.Name] = job
}
