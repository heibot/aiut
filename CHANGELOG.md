# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Monitoring System Mock**
  - `MetricClient` interface for metric operations
  - `AlertClient` interface for alert management
  - `MockMonitoringClient` with comprehensive monitoring simulation
  - Support for different metric types (counter, gauge, histogram, summary)
  - Alert lifecycle management (firing, resolved)
  - Thread-safe implementations with label-based filtering

- **Monitoring Assertions**
  - `MetricRecorded` for metric value verification
  - `MetricExists` and `MetricNotExists` for metric presence checks
  - `MetricValueInRange` for range-based validation
  - `AlertFiring` and `AlertResolved` for alert status verification
  - `AlertSeverity` for alert severity validation
  - `MetricCount` and `AlertCount` for quantity verification
  - `MetricRecent` for timestamp-based validation
  - `AlertDuration` for alert duration checking

- **Enhanced Examples**
  - Complete monitoring service testing examples
  - GPU temperature monitoring scenarios
  - Job status transition monitoring
  - Metric history and trend analysis

### Changed
- 重命名 `assertions/ai.go` 为 `assertions/assertions.go` 以提高清晰度
- Updated import paths from `github.com/aiut/testkit` to `github.com/heibot/aiut`
- Improved project documentation with monitoring examples

### Fixed
- Fixed Go module name consistency across all packages
- Resolved import path issues in all test files

### Security
- Nothing yet

## [0.1.0] - 2024-01-XX

### Added
- **初始发布** 分布式训练平台测试工具包
- **Kubernetes Mock Layer**
  - Complete K8s client interfaces (`TrainJobClient`, `PodClient`, `NodeClient`, `EventClient`)
  - Mock implementations for all K8s operations
  - Thread-safe mock implementations with watcher support
  - Support for PyTorchJob, Pod, Node, and Event management

- **GPU Resource Management**
  - `GPUManager` interface for GPU resource operations
  - `MockGPUManager` with comprehensive GPU simulation
  - GPU allocation and release functionality
  - GPU status monitoring (available, allocated, offline, error)
  - Memory usage, temperature, and utilization tracking

- **Storage System Mock**
  - `StorageClient` interface for object storage operations
  - `MockStorageClient` supporting S3/GCS-like operations
  - Object upload/download, bucket management
  - Metadata handling and ETag generation

- **Scenario Generators**
  - `JobBuilder` for fluent PyTorch job creation
  - `GPUBuilder` for GPU configuration
  - `NodeBuilder` for node setup
  - `PodBuilder` for pod configuration
  - `TestEnvironment` for complete test environment management

- **分布式训练断言**
  - `JobStatusTransition` 用于任务阶段验证
  - `ResourcesAllocated` 用于资源分配验证
  - `GPUAvailable` 用于GPU可用性检查
  - `GPUAllocated` 用于GPU分配验证
  - `ResourceUtilization` 用于性能监控
  - `MemoryUsage` 用于内存使用验证
  - `TemperatureSafe` 用于热安全检查

- **完整示例**
  - 任务调度器测试示例
  - GPU分配场景
  - 任务生命周期管理
  - 资源利用率测试
  - 失败和重启场景

- **文档**
  - 详细的README使用示例
  - API文档和代码示例
  - 贡献指南
  - MIT许可证

### 技术特性
- **线程安全实现** 所有Mock组件
- **流畅API设计** 便于测试场景创建
- **全面错误处理** 和验证
- **可扩展架构** 便于添加新的Mock和断言
- **性能优化** Mock实现

### 项目结构
```
aiut/
├── k8s/              # Kubernetes Mock实现
├── resource/         # 资源管理（GPU等）
├── storage/          # 存储系统Mock
├── scenarios/        # 测试场景构建器
├── assertions/       # 分布式训练专用断言
├── examples/         # 使用示例和测试
├── README.md         # 项目文档
├── CONTRIBUTING.md   # 贡献指南
├── CHANGELOG.md      # 版本历史
└── LICENSE           # MIT许可证
```

---

## 版本历史

- **0.1.0**: 初始发布，具备分布式训练平台核心Mock能力

## Release Notes

### v0.1.0 发布说明

这是分布式训练平台测试工具包的初始发布，为Go语言构建的分布式训练平台提供全面的测试能力。

**核心特性:**
- 完整的Kubernetes Mock用于训练任务管理
- GPU资源模拟和分配测试
- 存储系统Mock用于模型和数据管理
- 分布式训练专用断言用于训练场景
- 流畅API便于测试场景创建

**目标用户:**
- 分布式训练平台开发者
- 处理训练基础设施的DevOps工程师
- 测试训练工作流的QA工程师
- 开发分布式训练系统的研究人员

**快速开始:**
```bash
go get github.com/heibot/aiut
```

查看 [README.md](README.md) 了解详细的使用示例和文档。

---

有关此项目的更多信息，请访问 [https://github.com/heibot/aiut](https://github.com/heibot/aiut)。
