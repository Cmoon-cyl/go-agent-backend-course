# Go Agent 后端开发课程

这是为 CMoon 定制的 Go 后端学习课程，目标是从零 Go 基础过渡到可以参与飞书 Agent 后端开发。

## 组织方式

课程按章节组织。每个章节目录内部包含：

- `chapterXX-*.html`：本章主教程，中文、可视化、内容完整
- `examples/`：本章可运行示例代码
- `assignments/`：本章作业说明
- `reference/`：速查表或补充资料

当前章节：

```text
chapters/chapter01/
```

## 第 1 章

打开主教程：

```text
chapters/chapter01/chapter01-go-syntax-and-language-model.html
```

打开作业：

```text
chapters/chapter01/assignments/chapter01-practice.html
```

打开速查表：

```text
chapters/chapter01/reference/chapter01-syntax-cheatsheet.html
```

打开作业答案与讲解：

```text
chapters/chapter01/assignments/chapter01-solutions.html
```

## 本地运行

```powershell
go test ./...
go run ./chapters/chapter01/examples/basics
go run ./chapters/chapter01/examples/taskctl add "学习 slice"
go run ./chapters/chapter01/examples/taskctl list
```

## 课程路线

1. Go 完整语法与语言模型
2. Go Modules、Workspace 与后端项目结构
3. 并发与 Runtime 思维
4. HTTP 服务与中间件
5. 测试、Mock 与可维护性
6. 数据访问与缓存
7. RPC 与 CloudWeGo Kitex
8. Hertz 与生产级 HTTP API
9. 可观测性与线上诊断
10. Go 与 Python 协作
11. Agent 后端基础
12. Eino 与 Go 原生 Agent 编排
13. 飞书类协同产品后端专题
14. 综合项目
