package leak

import (
	"context"
	"testing"
)

func TestFixedDoesNotLeak(t *testing.T) {
	before := GoroutineCount()
	Fixed(context.Background(), 50)
	if after := GoroutineCount(); after > before+2 {
		t.Fatalf("Fixed 仍然泄漏: 之前 %d, 之后 %d", before, after)
	}
}

// TestLeakyDemonstratesLeak 故意展示泄漏现象；由于泄漏不可逆，默认跳过。
func TestLeakyDemonstratesLeak(t *testing.T) {
	t.Skip("Leaky 会永久泄漏 goroutine，运行本测试可观察数量增长")
	before := GoroutineCount()
	Leaky(10)
	t.Logf("之前 %d, 之后 %d", before, GoroutineCount())
}
