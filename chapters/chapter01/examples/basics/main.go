package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Cmoon-cyl/go-agent-backend-course/chapters/chapter01/examples/sets"
)

type userID string

type user struct {
	id   userID
	name string
}

func rename(u *user, name string) {
	u.name = name
}

type greeter interface {
	greet() string
}

func (u user) greet() string {
	return "你好，" + u.name
}

func parsePositive(n int) (int, error) {
	if n <= 0 {
		return 0, errors.New("n must be positive")
	}
	return n, nil
}

func statusText(status string) string {
	switch status {
	case "todo":
		return "待处理"
	case "doing":
		return "处理中"
	case "done":
		return "已完成"
	default:
		return "未知状态"
	}
}

func grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 60:
		return "C"
	default:
		return "D"
	}
}

func normalize(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprintf("%v", x)
	}
}

func main() {
	fmt.Println("== 变量与零值 ==")
	var count int
	name := "CMoon"
	fmt.Printf("count=%d name=%s\n", count, name)

	fmt.Println("\n== var / const / type ==")
	const defaultLimit = 20
	var (
		host  = "127.0.0.1"
		port  = 8080
		debug bool
	)
	var id userID = "u_001"
	fmt.Printf("host=%s port=%d debug=%v limit=%d id=%s type=%T\n", host, port, debug, defaultLimit, id, id)

	fmt.Println("\n== string、byte、rune ==")
	text := "飞书"
	fmt.Printf("%q 的字节数=%d，rune 数=%d\n", text, len(text), utf8.RuneCountInString(text))
	for byteIndex, r := range text {
		fmt.Printf("byteIndex=%d rune=%q\n", byteIndex, r)
	}

	fmt.Println("\n== slice 与 copy ==")
	items := []string{"go", "python", "java"}
	view := items[:2]
	copied := append([]string(nil), view...)
	items[0] = "golang"
	fmt.Printf("view=%v copied=%v original=%v\n", view, copied, items)

	fmt.Println("\n== map 与 ok 习惯 ==")
	scores := map[string]int{"go": 100, "python": 95}
	if score, ok := scores["java"]; ok {
		fmt.Println("java score", score)
	} else {
		fmt.Println("java 不存在，不能把零值误认为真实分数")
	}
	keys := make([]string, 0, len(scores))
	for key := range scores {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fmt.Println("稳定顺序输出 map:")
	for _, key := range keys {
		fmt.Printf("  %s=%d\n", key, scores[key])
	}

	fmt.Println("\n== struct 与 pointer ==")
	u := user{id: "u_001", name: "CMoon"}
	rename(&u, "CMoon Go")
	fmt.Printf("user=%+v greet=%s\n", u, u.greet())

	fmt.Println("\n== interface ==")
	var g greeter = u
	fmt.Println(g.greet())

	fmt.Println("\n== error ==")
	if _, err := parsePositive(0); err != nil {
		fmt.Println("收到预期错误:", err)
	}

	fmt.Println("\n== switch ==")
	fmt.Println("status todo:", statusText("todo"))
	fmt.Println("score 88:", grade(88))
	fmt.Println("normalize:", normalize("  hello go  "))

	fmt.Println("\n== fmt 格式化 ==")
	fmt.Printf("默认格式 %%v: %v\n", u)
	fmt.Printf("带字段名 %%+v: %+v\n", u)
	fmt.Printf("Go 语法 %%#v: %#v\n", u)
	fmt.Printf("类型 %%T: %T\n", u)
	fmt.Printf("带引号 %%q: %q\n", text)

	fmt.Println("\n== generic Set ==")
	languages := sets.New("go", "python", "go")
	fmt.Printf("集合大小=%d，包含 go=%v\n", languages.Len(), languages.Has("go"))
}
