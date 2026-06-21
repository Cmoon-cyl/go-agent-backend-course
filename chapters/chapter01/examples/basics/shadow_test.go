package main

import "testing"

func TestStatusText(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   string
	}{
		{name: "todo", status: "todo", want: "待处理"},
		{name: "done", status: "done", want: "已完成"},
		{name: "unknown", status: "blocked", want: "未知状态"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusText(tt.status); got != tt.want {
				t.Fatalf("statusText(%q)=%q, want %q", tt.status, got, tt.want)
			}
		})
	}
}
