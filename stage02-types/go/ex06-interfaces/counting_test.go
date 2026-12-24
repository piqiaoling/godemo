package countingwriter

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestCountingWriter(t *testing.T) {
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}

	var w io.Writer = cw
	n, err := fmt.Fprint(w, "hello 中文")
	if err != nil {
		t.Fatal(err)
	}
	if n != int(cw.Bytes) || cw.Bytes != int64(buf.Len()) {
		t.Fatalf("计数不一致: n=%d, Bytes=%d, buf.Len()=%d", n, cw.Bytes, buf.Len())
	}
	if buf.String() != "hello 中文" {
		t.Fatalf("写入内容错误: %q", buf.String())
	}
}
