package scanner

import "os"

// nopWriterStderr wraps os.Stderr so we can use fmt.Fprintf conveniently.
type nopWriterStderr struct{}

func (nopWriterStderr) Write(p []byte) (n int, err error) {
	return os.Stderr.Write(p)
}
