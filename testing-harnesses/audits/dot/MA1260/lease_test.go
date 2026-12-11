package bodytest

import (
	"bytes"
	"crypto/sha256"
	"io"
	"sync"
	"testing"
	"time"
)

type gateAt struct {
	reader          io.ReaderAt
	signal, release chan struct{}
	once            sync.Once
}

func (g *gateAt) ReadAt(b []byte, off int64) (int, error) {
	g.once.Do(func() { close(g.signal) })
	<-g.release
	return g.reader.ReadAt(b, off)
}
func await(t *testing.T, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(2 * time.Second):
		t.Fatal("local lease did not settle")
	}
}
func TestActiveReadOwnsSource(t *testing.T) {
	g := &gateAt{reader: bytes.NewReader([]byte("immutable stream")), signal: make(chan struct{}), release: make(chan struct{})}
	a := NewAttempt(g, 2, 5)
	done := make(chan struct{})
	defer func() {
		select {
		case <-g.release:
		default:
			close(g.release)
		}
	}()
	var n int
	var e error
	received := make([]byte, 5)
	go func() { n, e = a.Read(received); close(done) }()
	await(t, g.signal)
	closeReturned := make(chan struct{})
	go func() { a.Close(); close(closeReturned) }()
	await(t, closeReturned)
	select {
	case <-a.Drained():
		t.Fatal("active read unexpectedly drained")
	default:
	}
	close(g.release)
	await(t, done)
	await(t, a.Drained())
	if n != len(received) || e != nil || string(received) != "mutab" {
		t.Fatal(n, e, string(received))
	}
	if n, e := a.Read(received); n != 0 || e != io.ErrClosedPipe {
		t.Fatal("closed cursor reused", n, e)
	}
	a.Close()
}
func TestIndependentBoundedAttempts(t *testing.T) {
	d := make([]byte, 257953)
	for i := range d {
		d[i] = byte(i * 187 / 17)
	}
	r := bytes.NewReader(d)
	type bound struct{ start, n int }
	cases := []bound{{0, 1}, {17, 4097}, {4097, 65537}, {40, 257913}, {len(d), 0}}
	var wg sync.WaitGroup
	for range 8 {
		for _, x := range cases {
			wg.Go(func() {
				a := NewAttempt(r, int64(x.start), int64(x.n))
				data, e := io.ReadAll(a)
				if e != nil || len(data) != x.n || sha256.Sum256(data) != sha256.Sum256(d[x.start:x.start+x.n]) {
					t.Errorf("bounded attempt differs: %v %v", x, e)
				}
				a.Close()
				<-a.Drained()
			})
		}
	}
	wg.Wait()
}
