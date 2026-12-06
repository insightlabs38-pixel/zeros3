package main

import (
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"
)

type latency198 struct {
	io.ReaderAt
	delay time.Duration
}

func (r latency198) ReadAt(b []byte, n int64) (int, error) {
	if r.delay > 0 && len(b) > 0 {
		time.Sleep(r.delay)
	}
	return r.ReaderAt.ReadAt(b, n)
}
func TestLR98ReadRoundTrips(t *testing.T) {
	n := 64 << 20
	f := materialize198(t, t.TempDir(), n, 198401)
	verify, e := journalBlockHashes(f, int64(n), nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, lag := range []time.Duration{0, time.Millisecond} {
		for rep := range 3 {
			for z := range 3 {
				i := (z + rep) % 3
				w := []int{64 << 10, 256 << 10, 1 << 20}[i]
				reader := &trace198{ReaderAt: latency198{f, lag}}
				start := time.Now()
				out, e := hash198(reader, int64(n), 4, w)
				if e != nil || !reflect.DeepEqual(verify, out) {
					t.Fatalf("exhaustive shaped proof %v", e)
				}
				fmt.Printf("LR98DELAY %d %d %d %d %d\n", lag.Milliseconds(), rep, w, time.Since(start).Nanoseconds(), reader.calls.Load())
			}
		}
	}
}
