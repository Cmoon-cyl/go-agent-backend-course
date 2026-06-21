package sets

// Set 是一个最小泛型集合示例。
//
// T 使用 comparable 约束，因为 Go 的 map key 必须可以用 == 比较。
// 泛型适合这类“算法和业务类型无关”的代码。
type Set[T comparable] struct {
	items map[T]struct{}
}

// New 创建集合，并把传入值加入集合。
func New[T comparable](values ...T) Set[T] {
	s := Set[T]{items: make(map[T]struct{}, len(values))}
	for _, value := range values {
		s.Add(value)
	}
	return s
}

// Add 添加一个元素。
func (s Set[T]) Add(value T) {
	s.items[value] = struct{}{}
}

// Delete 删除一个元素。
func (s Set[T]) Delete(value T) {
	delete(s.items, value)
}

// Has 判断元素是否存在。
func (s Set[T]) Has(value T) bool {
	_, ok := s.items[value]
	return ok
}

// Len 返回集合大小。
func (s Set[T]) Len() int {
	return len(s.items)
}

// Values 返回集合元素快照。
//
// Go 的 map 遍历顺序不稳定，所以调用方不应该依赖返回顺序。
func (s Set[T]) Values() []T {
	out := make([]T, 0, len(s.items))
	for value := range s.items {
		out = append(out, value)
	}
	return out
}

// Union 返回两个集合的并集。
func (s Set[T]) Union(other Set[T]) Set[T] {
	out := New[T]()
	for value := range s.items {
		out.Add(value)
	}
	for value := range other.items {
		out.Add(value)
	}
	return out
}

// Intersect 返回两个集合的交集。
func (s Set[T]) Intersect(other Set[T]) Set[T] {
	out := New[T]()
	for value := range s.items {
		if other.Has(value) {
			out.Add(value)
		}
	}
	return out
}
