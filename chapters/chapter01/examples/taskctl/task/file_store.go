package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileStore 用 JSON 文件持久化任务。
//
// 这不是生产数据库方案，只用于本章展示：
// 1. 标准库 JSON 编码
// 2. 错误包装
// 3. 业务层通过接口切换存储实现
type FileStore struct {
	path string
}

type fileState struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

// NewFileStore 创建文件存储。
func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (s *FileStore) NextID(ctx context.Context) (int, error) {
	state, err := s.load(ctx)
	if err != nil {
		return 0, err
	}
	id := state.NextID
	state.NextID++
	if err := s.save(ctx, state); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *FileStore) Save(ctx context.Context, task Task) error {
	state, err := s.load(ctx)
	if err != nil {
		return err
	}

	replaced := false
	for i := range state.Tasks {
		if state.Tasks[i].ID == task.ID {
			state.Tasks[i] = task
			replaced = true
			break
		}
	}
	if !replaced {
		state.Tasks = append(state.Tasks, task)
	}

	return s.save(ctx, state)
}

func (s *FileStore) Get(ctx context.Context, id int) (Task, bool, error) {
	state, err := s.load(ctx)
	if err != nil {
		return Task{}, false, err
	}
	for _, task := range state.Tasks {
		if task.ID == id {
			return task, true, nil
		}
	}
	return Task{}, false, nil
}

func (s *FileStore) List(ctx context.Context) ([]Task, error) {
	state, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Task, len(state.Tasks))
	copy(out, state.Tasks)
	return out, nil
}

func (s *FileStore) load(ctx context.Context) (fileState, error) {
	if err := ctx.Err(); err != nil {
		return fileState{}, err
	}

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return fileState{NextID: 1}, nil
	}
	if err != nil {
		return fileState{}, fmt.Errorf("读取任务文件 %s: %w", s.path, err)
	}

	var state fileState
	if err := json.Unmarshal(data, &state); err != nil {
		return fileState{}, fmt.Errorf("解析任务文件 %s: %w", s.path, err)
	}
	if state.NextID <= 0 {
		state.NextID = 1
	}
	return state, nil
}

func (s *FileStore) save(ctx context.Context, state fileState) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("创建任务目录: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("编码任务文件: %w", err)
	}
	if err := os.WriteFile(s.path, data, 0o644); err != nil {
		return fmt.Errorf("写入任务文件 %s: %w", s.path, err)
	}
	return nil
}
