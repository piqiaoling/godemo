package countingwriter

import "io"

// CountingWriter 满足 io.Writer，同时记录累计写入的字节数。
type CountingWriter struct {
	W     io.Writer
	Bytes int64
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Bytes += int64(n)
	return n, err
}
