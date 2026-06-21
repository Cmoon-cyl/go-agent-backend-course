package task

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestServiceCreateAndList(t *testing.T) {
	ctx := context.Background()
	service := NewService(NewMemoryStore())
	service.now = func() time.Time {
		return time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	}

	created, err := service.Create(ctx, " 学习 Go ")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "学习 Go" || created.Status != StatusTodo {
		t.Fatalf("创建结果不符合预期: %#v", created)
	}

	tasks, err := service.List(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("期望 1 个任务，得到 %d", len(tasks))
	}
}

func TestServiceRejectsEmptyTitle(t *testing.T) {
	_, err := NewService(NewMemoryStore()).Create(context.Background(), "  ")
	if !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("期望 ErrEmptyTitle，得到 %v", err)
	}
}

func TestServiceComplete(t *testing.T) {
	ctx := context.Background()
	service := NewService(NewMemoryStore())

	created, err := service.Create(ctx, "完成作业")
	if err != nil {
		t.Fatal(err)
	}
	done, err := service.Complete(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !done.Done() {
		t.Fatalf("任务应该已完成: %#v", done)
	}

	openTasks, err := service.List(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(openTasks) != 0 {
		t.Fatalf("已完成任务不应出现在未完成列表: %#v", openTasks)
	}
}
