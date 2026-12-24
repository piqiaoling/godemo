package slicesx

// Filter 返回满足 pred 的元素，结果始终是新分配的切片，不与输入共享底层数组。
func Filter[T any](s []T, pred func(T) bool) []T {
	out := make([]T, 0, len(s))
	for _, v := range s {
		if pred(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map 对每个元素应用 f，结果始终是新分配的切片。
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// Chunk 把 s 按 size 分块；size <= 0 或 len(s) == 0 时返回空结果。
// 每个块都是独立拷贝，不与输入共享底层数组。
func Chunk[T any](s []T, size int) [][]T {
	if size <= 0 || len(s) == 0 {
		return [][]T{}
	}
	out := make([][]T, 0, (len(s)+size-1)/size)
	for i := 0; i < len(s); i += size {
		end := min(i+size, len(s))
		chunk := make([]T, end-i)
		copy(chunk, s[i:end])
		out = append(out, chunk)
	}
	return out
}
