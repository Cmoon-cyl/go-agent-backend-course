package main

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/Cmoon-cyl/go-agent-backend-course/chapters/chapter01/examples/sets"
)

type user struct {
	id   int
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

func main() {
	fmt.Println("== 变量与零值 ==")
	var count int
	name := "CMoon"
	fmt.Printf("count=%d name=%s\n", count, name)

	fmt.Println("\n== string、byte、rune ==")
	text := "飞书"
	fmt.Printf("%q 的字节数=%d，rune 数=%d\n", text, len(text), utf8.RuneCountInString(text))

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

	fmt.Println("\n== struct 与 pointer ==")
	u := user{id: 1, name: "CMoon"}
	rename(&u, "CMoon Go")
	fmt.Println(u.greet())

	fmt.Println("\n== interface ==")
	var g greeter = u
	fmt.Println(g.greet())

	fmt.Println("\n== error ==")
	if _, err := parsePositive(0); err != nil {
		fmt.Println("收到预期错误:", err)
	}

	fmt.Println("\n== generic Set ==")
	languages := sets.New("go", "python", "go")
	fmt.Printf("集合大小=%d，包含 go=%v\n", languages.Len(), languages.Has("go"))
}
