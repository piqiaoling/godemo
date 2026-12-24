package leak

import (
	"context"
	"testing"
)

func TestDetectLeak(t *testing.T) {
	if !Detect(func() { Leaky(5) }) {
		t.Fatal("检测器应发现故意写的泄漏")
	}
}

func TestFixedNoLeak(t *testing.T) {
	if Detect(func() { Fixed(context.Background(), 50) }) {
		t.Fatal("Fixed 不应泄漏 goroutine")
	}
}
