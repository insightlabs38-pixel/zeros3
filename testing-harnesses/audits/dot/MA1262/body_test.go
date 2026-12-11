package bodytest

import (
	"bytes"
	"crypto/sha256"
	"io"
	"sync"
	"testing"
	"time"
)

type blocked struct {
	in, out chan struct{}
	once    sync.Once
}

func (b *blocked) ReadAt(p []byte, off int64) (int, error) {
	b.once.Do(func() { close(b.in) })
	<-b.out
	for i := range p {
		p[i] = byte(off + int64(i))
	}
	return len(p), nil
}
func wait(t *testing.T, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(2 * time.Second):
		t.Fatal("lease did not settle")
	}
}
func TestCloseUnblocksBeforeSourceDrains(t *testing.T) {
	b := &blocked{in: make(chan struct{}), out: make(chan struct{})}
	defer func() {
		select {
		case <-b.out:
		default:
			close(b.out)
		}
	}()
	x := NewStream(b, 0, 128<<10)
	defer x.Close()
	done := make(chan struct{})
	var n int
	var e error
	go func() { n, e = x.Read(make([]byte, 17)); close(done) }()
	wait(t, b.in)
	x.Close()
	wait(t, done)
	if n != 0 || e != io.ErrClosedPipe {
		t.Fatal(n, e)
	}
	select {
	case <-x.Drained():
		t.Fatal("source released too early")
	default:
	}
	close(b.out)
	wait(t, x.Drained())
}
func TestBoundedShortConsumer(t *testing.T) {
	data := make([]byte, 3*ScratchBytes+17)
	for i := range data {
		data[i] = byte(i * 971 / 19)
	}
	for _, r := range []struct{ off, n int }{{0, 0}, {17, 1}, {10, ScratchBytes}, {17, ScratchBytes + 1}, {5, len(data) - 5}} {
		for _, readSize := range []int{7, 4091, ScratchBytes, 2 * ScratchBytes} {
			x := NewStream(bytes.NewReader(data), int64(r.off), int64(r.n))
			out := bytes.NewBuffer(nil)
			want := sha256.Sum256(data[r.off : r.off+r.n])
			scratch := make([]byte, readSize)
			for {
				n, e := x.Read(scratch)
				if n > 0 {
					out.Write(scratch[:n])
				}
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
			}
			x.Close()
			wait(t, x.Drained())
			if out.Len() != r.n || sha256.Sum256(out.Bytes()) != want {
				t.Fatal("read size or digest differs", r, readSize)
			}
		}
	}
}
