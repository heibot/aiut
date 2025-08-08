# 贡献指南

感谢您对分布式训练平台测试工具包的兴趣！本文档为贡献者提供指导方针和信息。

## 🤝 如何贡献

### 报告问题

在创建问题之前，请：

1. **搜索现有问题**，查看您的问题是否已经被报告
2. **查看文档**，看看您的问题是否已经有答案
3. **提供详细信息**，创建新问题时请包含完整信息

创建问题时，请包含：

- **问题描述**清晰明确
- **重现步骤**详细说明
- **预期行为**与实际行为的对比
- **环境详情**（Go版本、操作系统等）
- **代码示例**（如果适用）

### 功能建议

我们欢迎功能建议！建议功能时请：

1. **清楚描述使用场景**
2. **说明对社区的好处**
3. **提供使用示例**
4. **考虑实现复杂度**

### 代码贡献

#### 开发环境设置

1. **Fork仓库**
   - 在GitHub上Fork本项目

2. **克隆你的Fork**
   ```bash
   git clone https://github.com/heibot/aiut.git
   cd aiut
   ```
3. **创建功能分支**
   ```bash
   git checkout -b feature/your-feature-name
   ```
4. **进行修改**
5. **测试修改**
6. **提交并推送**
7. **创建Pull Request**

#### 代码规范

- **遵循Go约定**：使用`gofmt`和`golint`
- **编写测试**：所有新功能必须包含测试
- **更新文档**：保持README和示例的最新状态
- **使用有意义的提交信息**：遵循约定式提交格式

#### 提交信息格式

我们使用[约定式提交](https://www.conventionalcommits.org/)：

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

类型：
- `feat`：新功能
- `fix`：错误修复
- `docs`：文档更改
- `style`：代码样式更改（格式化等）
- `refactor`：代码重构
- `test`：添加或更新测试
- `chore`：维护任务

示例：
```
feat: 添加GPU温度监控
fix(k8s): 解决任务状态更新竞态条件
docs: 更新安装说明
test: 添加分布式训练场景覆盖率
```

#### 测试指南

- **单元测试**：为所有新功能编写测试
- **集成测试**：测试组件间的交互
- **覆盖率**：目标至少80%的测试覆盖率
- **Mock使用**：使用提供的Mock实现

示例测试结构：
```go
func TestNewFeature(t *testing.T) {
    // 准备
    mockClient := k8s.NewMockK8sClient()
    feature := NewFeature(mockClient)
    
    // 执行
    result, err := feature.DoSomething()
    
    // 断言
    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

## 🏗️ 项目结构

```
aiut/
├── k8s/              # Kubernetes Mock实现
├── resource/         # 资源管理（GPU等）
├── storage/          # 存储系统Mock
├── scenarios/        # 测试场景构建器
├── assertions/       # 分布式训练专用断言
├── examples/         # 使用示例和测试
├── docs/            # 文档（如需要）
└── tools/           # 开发工具（如需要）
```

## 🔧 开发指南

### 添加新的Mock

1. **在适当的包中定义接口**
2. **使用testify/mock实现Mock**
3. **添加常用测试场景的辅助方法**
4. **编写全面的测试**
5. **更新文档**

示例Mock结构：
```go
// 接口定义
type MyService interface {
    DoSomething(ctx context.Context, input string) (string, error)
}

// Mock实现
type MockMyService struct {
    mock.Mock
}

func (m *MockMyService) DoSomething(ctx context.Context, input string) (string, error) {
    args := m.Called(ctx, input)
    return args.String(0), args.Error(1)
}

// 辅助方法
func (m *MockMyService) AddTestData(input string, output string) {
    m.On("DoSomething", mock.Anything, input).Return(output, nil)
}
```

### 添加新的断言

1. **在assertions包中创建断言函数**
2. **遵循命名约定**：`AssertionName(t *testing.T, ...)`
3. **使用t.Helper()**获得更好的错误报告
4. **提供清晰的错误消息**

示例断言：
```go
func JobCompletedSuccessfully(t *testing.T, job *k8s.PyTorchJob) {
    t.Helper()
    
    assert.Equal(t, k8s.JobPhaseSucceeded, job.Status.Phase)
    
    // 检查完成条件
    completed := false
    for _, condition := range job.Status.Conditions {
        if condition.Type == "Completed" && condition.Status == "True" {
            completed = true
            break
        }
    }
    assert.True(t, completed, "未找到任务完成条件")
}
```

### 添加新的场景

1. **在scenarios包中创建场景构建器**
2. **使用流畅API**便于配置
3. **提供合理的默认值**
4. **包含验证**

示例场景构建器：
```go
type MyScenarioBuilder struct {
    scenario *MyScenario
}

func NewMyScenario(name string) *MyScenarioBuilder {
    return &MyScenarioBuilder{
        scenario: &MyScenario{
            Name: name,
            // 设置默认值
        },
    }
}

func (b *MyScenarioBuilder) WithOption(value string) *MyScenarioBuilder {
    b.scenario.Option = value
    return b
}

func (b *MyScenarioBuilder) Build() *MyScenario {
    return b.scenario
}
```

## 🧪 测试

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行覆盖率测试
go test ./... -coverprofile=coverage.out

# 运行特定包的测试
go test ./k8s/...

# 运行详细输出测试
go test ./... -v

# 运行竞态检测测试
go test ./... -race
```

### 测试覆盖率

我们追求高测试覆盖率。检查覆盖率：

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### 基准测试

对于性能关键代码，包含基准测试：

```go
func BenchmarkMyFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        MyFunction()
    }
}
```

## 📝 文档

### 代码注释

- **为所有公共API导出**清晰的注释
- **使用Go doc格式**进行包和函数文档
- **在注释中包含示例**（如有帮助）

示例：
```go
// JobScheduler管理训练任务的创建和生命周期。
// 它提供任务管理操作的高级接口。
type JobScheduler struct {
    k8sClient  k8s.K8sClient
    gpuManager resource.GPUManager
}

// CreateJob使用指定配置创建新的训练任务。
// 它验证资源并处理向集群提交任务。
func (s *JobScheduler) CreateJob(ctx context.Context, job *k8s.PyTorchJob) error {
    // 实现...
}
```

### README更新

添加新功能时：

1. **更新功能部分**（如果添加新功能）
2. **在使用示例部分添加使用示例**
3. **更新API文档**（如果接口更改）
4. **添加安装说明**（如果需要新依赖）

## 🔄 Pull Request流程

1. **从`main`创建功能分支**
2. **按照上述指南进行修改**
3. **彻底测试** - 所有测试必须通过
4. **根据需要更新文档**
5. **创建Pull Request**并附上清晰描述

### PR描述模板

```markdown
## 描述
简要描述更改

## 更改类型
- [ ] 错误修复
- [ ] 新功能
- [ ] 文档更新
- [ ] 测试添加
- [ ] 重构

## 测试
- [ ] 所有测试通过
- [ ] 为新功能添加新测试
- [ ] 文档已更新

## 检查清单
- [ ] 代码遵循项目样式指南
- [ ] 完成自我审查
- [ ] 在必要时对代码进行注释
- [ ] 文档已更新
```

## 🏷️ 发布流程

1. **从`main`创建发布分支**
2. **更新版本号和变更日志**
3. **为发布创建Pull Request**
4. **审查并合并后**，创建GitHub发布
5. **使用语义版本控制标记发布**

## 📞 获取帮助

- **GitHub Issues**：用于错误报告和功能请求
- **GitHub Discussions**：用于问题和一般讨论
- **邮件**：heibot@163.com（私人事务）

## 🙏 认可

贡献者将在以下方面得到认可：

- **README.md**贡献者部分
- **发布说明**中的重要贡献
- **GitHub贡献者**页面

感谢您为分布式训练平台测试工具包做出贡献！🚀
