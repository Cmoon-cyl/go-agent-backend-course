package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/Cmoon-cyl/go-agent-backend-course/chapters/chapter01/examples/taskctl/task"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	store := task.NewFileStore(defaultDataPath())
	service := task.NewService(store)

	switch args[0] {
	case "add":
		return add(ctx, service, args[1:])
	case "done":
		return done(ctx, service, args[1:])
	case "list":
		return list(ctx, service, args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("未知命令 %q", args[0])
	}
}

func add(ctx context.Context, service *task.Service, args []string) error {
	if len(args) == 0 {
		return task.ErrEmptyTitle
	}
	created, err := service.Create(ctx, strings.Join(args, " "))
	if err != nil {
		return err
	}
	fmt.Printf("已创建任务 #%d：%s\n", created.ID, created.Title)
	return nil
}

func done(ctx context.Context, service *task.Service, args []string) error {
	if len(args) != 1 {
		return errors.New("done 命令需要一个任务 ID")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("解析任务 ID: %w", err)
	}
	completed, err := service.Complete(ctx, id)
	if err != nil {
		return err
	}
	fmt.Printf("已完成任务 #%d：%s\n", completed.ID, completed.Title)
	return nil
}

func list(ctx context.Context, service *task.Service, args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	all := flags.Bool("all", false, "显示已完成任务")
	if err := flags.Parse(args); err != nil {
		return err
	}

	tasks, err := service.List(ctx, *all)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("暂无任务")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\t状态\t标题")
	for _, item := range tasks {
		fmt.Fprintf(writer, "%d\t%s\t%s\n", item.ID, item.Status, item.Title)
	}
	return writer.Flush()
}

func printUsage() {
	fmt.Println(`taskctl - 第 1 章任务管理示例

用法:
  go run ./chapters/chapter01/examples/taskctl add "学习 slice"
  go run ./chapters/chapter01/examples/taskctl list
  go run ./chapters/chapter01/examples/taskctl list --all
  go run ./chapters/chapter01/examples/taskctl done 1`)
}

func defaultDataPath() string {
	return filepath.Join("chapters", "chapter01", "examples", "taskctl", "data", "tasks.json")
}
