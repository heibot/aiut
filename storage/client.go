package storage

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"bytes"
	"crypto/md5"

	"github.com/stretchr/testify/mock"
)

// ObjectInfo 表示存储对象的信息
type ObjectInfo struct {
	Key          string            // 对象键
	Size         int64             // 对象大小
	LastModified time.Time         // 最后修改时间
	ETag         string            // ETag
	ContentType  string            // 内容类型
	Metadata     map[string]string // 元数据
}

// StorageClient 定义对象存储操作接口
type StorageClient interface {
	// PutObject 上传对象到存储
	PutObject(ctx context.Context, bucket, key string, data io.Reader, metadata map[string]string) error

	// GetObject 从存储下载对象
	GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error)

	// DeleteObject 从存储删除对象
	DeleteObject(ctx context.Context, bucket, key string) error

	// ListObjects 列出存储桶中的对象（可选前缀）
	ListObjects(ctx context.Context, bucket, prefix string) ([]*ObjectInfo, error)

	// ObjectExists 检查对象是否存在
	ObjectExists(ctx context.Context, bucket, key string) (bool, error)

	// GetObjectInfo 获取对象信息
	GetObjectInfo(ctx context.Context, bucket, key string) (*ObjectInfo, error)

	// CopyObject 在同一存储中复制对象
	CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error

	// CreateBucket 创建新的存储桶
	CreateBucket(ctx context.Context, bucket string) error

	// DeleteBucket 删除存储桶
	DeleteBucket(ctx context.Context, bucket string) error

	// ListBuckets 列出所有存储桶
	ListBuckets(ctx context.Context) ([]string, error)
}

// MockStorageClient 是StorageClient的Mock实现
type MockStorageClient struct {
	mock.Mock
	buckets map[string]map[string]*MockObject // 存储桶映射
	mu      sync.RWMutex                      // 读写锁
}

// MockObject 表示存储中的Mock对象
type MockObject struct {
	Key          string            // 对象键
	Data         []byte            // 对象数据
	Size         int64             // 对象大小
	LastModified time.Time         // 最后修改时间
	ETag         string            // ETag
	ContentType  string            // 内容类型
	Metadata     map[string]string // 元数据
}

// NewMockStorageClient 创建新的Mock存储客户端
func NewMockStorageClient() *MockStorageClient {
	return &MockStorageClient{
		buckets: make(map[string]map[string]*MockObject),
	}
}

// PutObject Mock对象上传
func (m *MockStorageClient) PutObject(ctx context.Context, bucket, key string, data io.Reader, metadata map[string]string) error {
	args := m.Called(ctx, bucket, key, data, metadata)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		// 读取数据
		objectData, err := io.ReadAll(data)
		if err != nil {
			return err
		}

		// 确保存储桶存在
		if m.buckets[bucket] == nil {
			m.buckets[bucket] = make(map[string]*MockObject)
		}

		// 创建或更新对象
		m.buckets[bucket][key] = &MockObject{
			Key:          key,
			Data:         objectData,
			Size:         int64(len(objectData)),
			LastModified: time.Now(),
			ETag:         generateETag(objectData),
			ContentType:  "application/octet-stream",
			Metadata:     metadata,
		}
	}

	return args.Error(0)
}

// GetObject Mock对象下载
func (m *MockStorageClient) GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	args := m.Called(ctx, bucket, key)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()

		if bucketObjects, exists := m.buckets[bucket]; exists {
			if obj, exists := bucketObjects[key]; exists {
				return io.NopCloser(bytes.NewReader(obj.Data)), nil
			}
		}
		return nil, fmt.Errorf("对象 %s 在存储桶 %s 中未找到", key, bucket)
	}

	return nil, args.Error(1)
}

// DeleteObject Mock对象删除
func (m *MockStorageClient) DeleteObject(ctx context.Context, bucket, key string) error {
	args := m.Called(ctx, bucket, key)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		if bucketObjects, exists := m.buckets[bucket]; exists {
			delete(bucketObjects, key)
		}
	}

	return args.Error(0)
}

// ListObjects Mock对象列表
func (m *MockStorageClient) ListObjects(ctx context.Context, bucket, prefix string) ([]*ObjectInfo, error) {
	args := m.Called(ctx, bucket, prefix)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()

		var objects []*ObjectInfo
		if bucketObjects, exists := m.buckets[bucket]; exists {
			for key, obj := range bucketObjects {
				if strings.HasPrefix(key, prefix) {
					objects = append(objects, &ObjectInfo{
						Key:          obj.Key,
						Size:         obj.Size,
						LastModified: obj.LastModified,
						ETag:         obj.ETag,
						ContentType:  obj.ContentType,
						Metadata:     obj.Metadata,
					})
				}
			}
		}
		return objects, nil
	}

	return nil, args.Error(1)
}

// ObjectExists Mock对象存在性检查
func (m *MockStorageClient) ObjectExists(ctx context.Context, bucket, key string) (bool, error) {
	args := m.Called(ctx, bucket, key)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()

		if bucketObjects, exists := m.buckets[bucket]; exists {
			_, exists := bucketObjects[key]
			return exists, nil
		}
		return false, nil
	}

	return args.Bool(0), args.Error(1)
}

// GetObjectInfo Mock获取对象信息
func (m *MockStorageClient) GetObjectInfo(ctx context.Context, bucket, key string) (*ObjectInfo, error) {
	args := m.Called(ctx, bucket, key)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()

		if bucketObjects, exists := m.buckets[bucket]; exists {
			if obj, exists := bucketObjects[key]; exists {
				return &ObjectInfo{
					Key:          obj.Key,
					Size:         obj.Size,
					LastModified: obj.LastModified,
					ETag:         obj.ETag,
					ContentType:  obj.ContentType,
					Metadata:     obj.Metadata,
				}, nil
			}
		}
		return nil, fmt.Errorf("对象 %s 在存储桶 %s 中未找到", key, bucket)
	}

	return nil, args.Error(1)
}

// CopyObject Mock对象复制
func (m *MockStorageClient) CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error {
	args := m.Called(ctx, srcBucket, srcKey, dstBucket, dstKey)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		// 获取源对象
		var srcObj *MockObject
		if bucketObjects, exists := m.buckets[srcBucket]; exists {
			if obj, exists := bucketObjects[srcKey]; exists {
				srcObj = obj
			}
		}

		if srcObj == nil {
			return fmt.Errorf("源对象 %s 在存储桶 %s 中未找到", srcKey, srcBucket)
		}

		// 确保目标存储桶存在
		if m.buckets[dstBucket] == nil {
			m.buckets[dstBucket] = make(map[string]*MockObject)
		}

		// 复制对象
		m.buckets[dstBucket][dstKey] = &MockObject{
			Key:          dstKey,
			Data:         srcObj.Data,
			Size:         srcObj.Size,
			LastModified: time.Now(),
			ETag:         srcObj.ETag,
			ContentType:  srcObj.ContentType,
			Metadata:     srcObj.Metadata,
		}
	}

	return args.Error(0)
}

// CreateBucket Mock存储桶创建
func (m *MockStorageClient) CreateBucket(ctx context.Context, bucket string) error {
	args := m.Called(ctx, bucket)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.buckets[bucket] = make(map[string]*MockObject)
	}

	return args.Error(0)
}

// DeleteBucket Mock存储桶删除
func (m *MockStorageClient) DeleteBucket(ctx context.Context, bucket string) error {
	args := m.Called(ctx, bucket)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.buckets, bucket)
	}

	return args.Error(0)
}

// ListBuckets Mock存储桶列表
func (m *MockStorageClient) ListBuckets(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()

		buckets := make([]string, 0, len(m.buckets))
		for bucket := range m.buckets {
			buckets = append(buckets, bucket)
		}
		return buckets, nil
	}

	return nil, args.Error(1)
}

// generateETag 为Mock对象生成简单的ETag
func generateETag(data []byte) string {
	hash := md5.Sum(data)
	return fmt.Sprintf("%x", hash)
}

// AddObject 为测试添加对象到Mock存储
func (m *MockStorageClient) AddObject(bucket, key string, data []byte, metadata map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.buckets[bucket] == nil {
		m.buckets[bucket] = make(map[string]*MockObject)
	}

	m.buckets[bucket][key] = &MockObject{
		Key:          key,
		Data:         data,
		Size:         int64(len(data)),
		LastModified: time.Now(),
		ETag:         generateETag(data),
		ContentType:  "application/octet-stream",
		Metadata:     metadata,
	}
}

// GetObjectData 获取对象的原始数据用于测试
func (m *MockStorageClient) GetObjectData(bucket, key string) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if bucketObjects, exists := m.buckets[bucket]; exists {
		if obj, exists := bucketObjects[key]; exists {
			return obj.Data, true
		}
	}
	return nil, false
}
