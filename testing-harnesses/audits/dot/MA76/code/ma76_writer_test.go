package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"runtime"
	"testing"
	"time"
)

func ma76WriterFixture(size int) []byte {
	rr := rand.New(rand.NewSource(4897))
	a := make([]byte, size)
	rr.Read(a)
	return a
}

type ma76SlowOrdered struct {
	b       bytes.Buffer
	changed bool
}

func (w *ma76SlowOrdered) Write(p []byte) (int, error) {
	// Retain nothing after Write returns, but force another runnable owner
	// to get a scheduling opportunity while native CStore may alias input.
	before := sha256.Sum256(p)
	runtime.Gosched()
	if sha256.Sum256(p) != before {
		w.changed = true
	}
	return w.b.Write(p)
}

var errMA76Failure = errors.New("test injected writer failure")

type ma76FailAfter struct {
	writes int
}

func (w *ma76FailAfter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes >= 7 {
		return 0, errMA76Failure
	}
	return len(p), nil
}
func TestMA76ParallelWriterLifetimes(t *testing.T) {
	a := ma76WriterFixture(2*1024*1024 + 8)
	l := ma76Layout(len(a), ncNumcoreDF32, 128)
	var same [32]byte
	for _, workers := range []int{1, 2, 4, 8} {
		for retry := 0; retry < 2; retry++ {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			var w ma76SlowOrdered
			st, err := ncNumcoreEncode(ctx, &w, bytes.NewReader(a), l, nil, nil, nil, ncNumcoreEncOpts{Workers: workers, Window: 8192, NoNarrow: true})
			cancel()
			if st == nil || err != nil || w.changed || st.Windows != 65 {
				t.Fatal(workers, st, w.changed, err)
			}
			sum := sha256.Sum256(w.b.Bytes())
			obj, err := ncNumcoreOpenObject(bytes.NewReader(w.b.Bytes()), int64(w.b.Len()))
			if err != nil || obj.FileSHA != ncNumcoreID(sha256.Sum256(a)) {
				t.Fatalf("writer object integrity: %v", err)
			}
			store := 0
			for _, win := range obj.T[0].W {
				if win.Coder == ncNumcoreCStore {
					store++
				}
			}
			if store < 60 {
				t.Fatalf("fixture has only %d stored/alias windows", store)
			}
			if workers == 1 && retry == 0 {
				same = sum
			}
			if sum != same {
				t.Fatalf("parallel archive differed %d/%d", workers, retry)
			}
			fmt.Printf("ma76-out writer workers=%d run=%d bytes=%d sha=%x modes=%v\n", workers, retry, w.b.Len(), sum, st.ModeCount)
		}
	}
	for _, workers := range []int{1, 4, 8} {
		done := make(chan error, 1)
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		go func() {
			_, e := ncNumcoreEncode(ctx, &ma76FailAfter{}, bytes.NewReader(a), l, nil, nil, nil, ncNumcoreEncOpts{Workers: workers, Window: 8192, NoNarrow: true})
			done <- e
		}()
		select {
		case e := <-done:
			if !errors.Is(e, errMA76Failure) {
				t.Fatal(workers, e)
			}
		case <-ctx.Done():
			t.Fatalf("writer did not return error with %d workers", workers)
		}
		cancel()
	}
}

func BenchmarkMA76WriterPool(b *testing.B) {
	a := ma76WriterFixture(4 * 1024 * 1024)
	l := ma76Layout(len(a), ncNumcoreDF32, 128)
	for _, workers := range []int{1, 4} {
		o := ncNumcoreEncOpts{Workers: workers, Window: 8192, NoNarrow: true, NoVerify: true}
		b.Run(fmt.Sprint(workers), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(a)))
			for b.Loop() {
				st, e := ncNumcoreEncode(context.Background(), io.Discard, bytes.NewReader(a), l, nil, nil, nil, o)
				if e != nil || st.Windows != 128 {
					b.Fatal(e, st)
				}
			}
		})
	}
}
