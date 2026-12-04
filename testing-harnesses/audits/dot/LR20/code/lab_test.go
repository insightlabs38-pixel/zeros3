package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"
)

// The integration wrapper maps the same tests to the incumbent or to the
// new sized start. Release is a no-op except in the recycling variants.
func TestLR20ProofAndPieceBoundaries(t *testing.T) {
	const k = repStreamPiece
	bad := errors.New("decoder proof check did not succeed")
	for _, g := range []struct {
		expected, n int
		fail        bool
		want        int
	}{
		{1, 1, true, 0}, {4096, 4096, true, 0}, {4096, 8193, true, 0}, {k - 1, k - 1, true, 0},
		{k, k, true, k}, {k + 127, k + 127, true, k}, {4096, 10000, false, 10000},
		{4, 0, false, 0}, {k - 1, k - 1, false, k - 1}, {2*k + 777, 2*k + 777, false, 2*k + 777},
	} {
		p := make([]byte, g.n)
		for i := range p {
			p[i] = byte(i/251 + i*31)
		}
		rd := lr20Start(int64(g.expected), func(w io.Writer) error {
			for at := 0; at < len(p); {
				end := min(len(p), at+37+(at%10331))
				_, e := w.Write(p[at:end])
				if e != nil {
					return e
				}
				at = end
			}
			if g.fail {
				return bad
			}
			return nil
		})
		var got []byte
		var pieces []int
		for {
			q, e := rd.next()
			if e != nil {
				if g.fail && !errors.Is(e, bad) || !g.fail && e != io.EOF {
					t.Fatal(g, e)
				}
				break
			}
			pieces = append(pieces, len(q))
			got = append(got, q...)
			lr20Release(rd, q)
		}
		rd.close()
		if !bytes.Equal(got, p[:g.want]) {
			t.Fatal("premature or changed stream", g, len(got), pieces)
		}
		for i, k := range pieces {
			if ((i+1) < len(pieces) || g.fail) && k != repStreamPiece {
				t.Fatal("changed publication boundary", g, pieces)
			}
		}
	}
}

func TestLR20UnscopedRetentionAndClose(t *testing.T) {
	one := bytes.Repeat([]byte{17}, repStreamPiece)
	two := bytes.Repeat([]byte{29}, repStreamPiece)
	rd := lr20Start(int64(11*repStreamPiece), func(w io.Writer) error {
		for i := 0; i < 11; i++ {
			p := two
			if i == 0 {
				p = one
			}
			if _, e := w.Write(p); e != nil {
				return e
			}
		}
		return nil
	})
	hold, e := rd.next()
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 10; i++ {
		p, e := rd.next()
		if e != nil || !bytes.Equal(p, two) {
			t.Fatal(i, e)
		}
	}
	if !bytes.Equal(hold, one) {
		t.Fatal("unscoped next unexpectedly recycled earlier bytes")
	}
	rd.close()
	// The producer fills the queue before close; the test does not need any
	// transport or external system state to check its bounded cancellation.
	produced := make(chan struct{})
	ready := make(chan struct{})
	rd = lr20Start(int64(16*repStreamPiece), func(w io.Writer) error {
		defer close(produced)
		for i := 0; i < 16; i++ {
			if i == 4 {
				close(ready)
			}
			if _, e := w.Write(two); e != nil {
				return e
			}
		}
		return nil
	})
	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("producer did not encounter backpressure")
	}
	ended := make(chan struct{})
	go func() { rd.close(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(2 * time.Second):
		t.Fatal("close left backpressure blocked")
	}
	<-produced
}

// Narrow synchronous acknowledgment model. It is not an objectReader and
// intentionally requires callers to consume the received span before ack.
type lr20Ack struct {
	frames  chan []byte
	confirm chan struct{}
	done    chan struct{}
	closed  chan struct{}
}

func lr20StartAck(p []byte, quantum int) *lr20Ack {
	a := &lr20Ack{frames: make(chan []byte), confirm: make(chan struct{}), done: make(chan struct{}), closed: make(chan struct{})}
	go func() {
		defer close(a.closed)
		defer close(a.frames)
		for off := 0; off < len(p); off += quantum {
			end := min(len(p), off+quantum)
			select {
			case a.frames <- p[off:end]:
			case <-a.done:
				return
			}
			// A successfully handed frame is not abandoned even on cancellation;
			// the consumer must acknowledge it after consuming or declining it.
			<-a.confirm
			select {
			case <-a.done:
				return
			default:
			}
		}
	}()
	return a
}
func TestLR20AckControl(t *testing.T) {
	p := bytes.Repeat([]byte{173}, 2*repStreamPiece+77)
	a := lr20StartAck(p, repStreamPiece)
	first := <-a.frames
	if len(first) != repStreamPiece || !bytes.Equal(first, p[:len(first)]) {
		t.Fatal("lost first frame")
	}
	close(a.done)
	// Cancellation cannot return ownership while a received frame is live.
	select {
	case <-a.closed:
		t.Fatal("borrow returned before acknowledgment")
	default:
	}
	a.confirm <- struct{}{}
	select {
	case <-a.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("ack did not release cancellation")
	}
}

var lr20Blackhole byte

func BenchmarkLR20Output(b *testing.B) {
	for _, n := range []int{4096, 65536, 262143, 262145, 2 << 20, 16 << 20} {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(i*127 + i/251)
		}
		for _, quantum := range []int{4096, 262144} {
			b.Run(fmt.Sprintf("n%d/q%d", n, quantum), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(n))
				for b.Loop() {
					rd := lr20Start(int64(n), func(w io.Writer) error {
						for at := 0; at < len(p); at += quantum {
							if _, e := w.Write(p[at:min(len(p), at+quantum)]); e != nil {
								return e
							}
						}
						return nil
					})
					at := 0
					for {
						q, e := rd.next()
						if e == io.EOF {
							break
						}
						if e != nil {
							b.Fatal(e)
						}
						at += len(q)
						lr20Blackhole ^= q[0]
						lr20Release(rd, q)
					}
					rd.close()
					if at != len(p) {
						b.Fatal(at)
					}
				}
			})
		}
	}
}
func BenchmarkLR20Acknowledgment(b *testing.B) {
	for _, n := range []int{256 << 10, 2 << 20, 16 << 20} {
		p := make([]byte, n)
		b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(n))
			for b.Loop() {
				a := lr20StartAck(p, repStreamPiece)
				count := 0
				for q := range a.frames {
					lr20Blackhole ^= q[0]
					count += len(q)
					a.confirm <- struct{}{}
				}
				<-a.closed
				if count != n {
					b.Fatal(count)
				}
			}
		})
	}
}
