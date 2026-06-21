package task

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrEmptyTitle = errors.New("empty task title")
	ErrNotFound   = errors.New("task not found")
	ErrInvalidID  = errors.New("invalid task id")
)

// Status 用自定义 string 类型表达任务状态。
//
// 和直接散落字符串相比，这样可以让状态集合更集中，后续也更容易校验。
type Status string

const (
	StatusTodo Status = "todo"
	StatusDone Status = "done"
)

// Task 是本章贯穿示例的数据模型。
//
// 字段用大写开头，方便 JSON 编码和其他包访问。
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    time.Time `json:"done_at,omitempty"`
}

// Done 返回任务是否完成。
func (t Task) Done() bool {
	return t.Status == StatusDone
}

// Store 是 Service 依赖的存储能力。
//
// 这个接口由调用方定义，只包含 Service 真正需要的方法。
// 这是 Go 里常见的“小接口”思维。
type Store interface {
	NextID(ctx context.Context) (int, error)
	Save(ctx context.Context, task Task) error
	Get(ctx context.Context, id int) (Task, bool, error)
	List(ctx context.Context) ([]Task, error)
}

// Service 承载任务业务逻辑。
//
// 它不知道任务存在哪里，只依赖 Store 接口。
type Service struct {
	store Store
	now   func() time.Time
}

// NewService 创建业务服务。
func NewService(store Store) *Service {
	return &Service{
		store: store,
		now:   time.Now,
	}
}

// Create 创建任务。
func (s *Service) Create(ctx context.Context, title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}

	id, err := s.store.NextID(ctx)
	if err != nil {
		return Task{}, fmt.Errorf("生成任务 ID: %w", err)
	}

	task := Task{
		ID:        id,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: s.now(),
	}
	if err := s.store.Save(ctx, task); err != nil {
		return Task{}, fmt.Errorf("保存任务: %w", err)
	}
	return task, nil
}

// Complete 把任务标记为完成。
func (s *Service) Complete(ctx context.Context, id int) (Task, error) {
	if id <= 0 {
		return Task{}, ErrInvalidID
	}

	task, ok, err := s.store.Get(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("读取任务 %d: %w", id, err)
	}
	if !ok {
		return Task{}, fmt.Errorf("%w: %d", ErrNotFound, id)
	}

	task.Status = StatusDone
	task.DoneAt = s.now()
	if err := s.store.Save(ctx, task); err != nil {
		return Task{}, fmt.Errorf("保存任务 %d: %w", id, err)
	}
	return task, nil
}

// List 列出任务。
func (s *Service) List(ctx context.Context, includeDone bool) ([]Task, error) {
	tasks, err := s.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("列出任务: %w", err)
	}

	out := make([]Task, 0, len(tasks))
	for _, item := range tasks {
		if includeDone || !item.Done() {
			out = append(out, item)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}
