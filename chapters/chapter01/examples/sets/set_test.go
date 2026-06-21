package sets

import "testing"

func TestSetOperations(t *testing.T) {
	a := New("go", "python", "java")
	b := New("go", "rust")

	if !a.Has("python") {
		t.Fatal("期望集合包含 python")
	}

	a.Delete("java")
	if a.Has("java") {
		t.Fatal("期望 java 已被删除")
	}

	union := a.Union(b)
	for _, value := range []string{"go", "python", "rust"} {
		if !union.Has(value) {
			t.Fatalf("期望并集包含 %s", value)
		}
	}

	intersection := a.Intersect(b)
	if intersection.Len() != 1 || !intersection.Has("go") {
		t.Fatalf("交集不符合预期: %#v", intersection.Values())
	}
}
