package task

import (
	"context"
	"maps"
)

// MemoryStore 是最简单的内存存储实现。
//
// 它适合教学和单元测试。并发安全会在第 3 章系统学习，这里先保持模型简单。
type MemoryStore struct {
	nextID int
	tasks  map[int]Task
}

// NewMemoryStore 创建内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 1,
		tasks:  make(map[int]Task),
	}
}

// NextID 生成自增 ID。
func (s *MemoryStore) NextID(context.Context) (int, error) {
	id := s.nextID
	s.nextID++
	return id, nil
}

// Save 保存任务。
func (s *MemoryStore) Save(_ context.Context, task Task) error {
	s.tasks[task.ID] = task
	return nil
}

// Get 按 ID 获取任务。
func (s *MemoryStore) Get(_ context.Context, id int) (Task, bool, error) {
	task, ok := s.tasks[id]
	return task, ok, nil
}

// List 返回任务快照。
func (s *MemoryStore) List(context.Context) ([]Task, error) {
	cloned := maps.Clone(s.tasks)
	out := make([]Task, 0, len(cloned))
	for _, item := range cloned {
		out = append(out, item)
	}
	return out, nil
}
