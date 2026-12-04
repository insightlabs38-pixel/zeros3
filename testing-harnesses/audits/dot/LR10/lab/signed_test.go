package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lr10Sample struct {
	put, get, peek []time.Duration
	wall           time.Duration
}

func lr10SignedPercent(v []time.Duration, p int) int64 {
	slices.Sort(v)
	return v[(len(v)*p+99)/100-1].Nanoseconds()
}
func lr10Payload(i int) []byte {
	var k [8]byte
	binary.LittleEndian.PutUint64(k[:], uint64(i))
	sum := sha256.Sum256(k[:])
	p := bytes.Repeat(sum[:], 64)
	copy(p, k[:])
	return p
}

func lr10SignedTrial(t *testing.T, mode uint8, n int) lr10Sample {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	client, stop := newDF20Client(t, s, 4)
	defer stop()
	hot := lr10Payload(n + 1)
	if err := client.put("existing/reference", hot, 0); err != nil {
		t.Fatal(err)
	}
	q := newOptSched(defaultServeOptimizePolicy(), time.Hour, 2*time.Hour, 0)
	q.lr10Mode = mode
	var advance atomic.Int64
	q.now = func() time.Time { return time.Now().Add(time.Duration(advance.Load())) }
	q.attach(s)
	defer s.optQ.Store(nil)
	// The fresh store has no unaccounted optimizer backlog; only measure this
	// trial's actual signed object commits.
	q.mu.Lock()
	q.all = nil
	q.mu.Unlock()
	paths := make([]string, n)
	bodies := make([][]byte, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("lane/%04d/object", i)
		bodies[i] = lr10Payload(i)
	}
	out := lr10Sample{put: make([]time.Duration, n), get: make([]time.Duration, n), peek: make([]time.Duration, n)}
	poke := make(chan int, 16)
	start := make(chan struct{})
	faults := make(chan error, 8)
	var write, other sync.WaitGroup
	for worker := 0; worker < 2; worker++ {
		write.Add(1)
		go func(w int) {
			defer write.Done()
			<-start
			for i := w; i < n; i += 2 {
				t0 := time.Now()
				err := client.put(paths[i], bodies[i], 0)
				out.put[i] = time.Since(t0)
				if err != nil {
					faults <- err
					return
				}
				poke <- i
			}
		}(worker)
		other.Add(1)
		go func(w int) {
			defer other.Done()
			<-start
			for i := w; i < n; i += 2 {
				t0 := time.Now()
				data, _, err := client.do(http.MethodGet, "/b/existing/reference", nil)
				out.get[i] = time.Since(t0)
				if err != nil || !bytes.Equal(data, hot) {
					faults <- fmt.Errorf("signed GET %d: %w", i, err)
					return
				}
			}
		}(worker)
	}
	other.Add(1)
	go func() {
		defer other.Done()
		<-start
		var bad error
		for i := range poke {
			t0 := time.Now()
			at, ok := q.nextDue()
			out.peek[i] = time.Since(t0)
			if !ok || at.Before(t0) {
				bad = fmt.Errorf("missing future deadline %d", i)
			}
		}
		if bad != nil {
			faults <- bad
		}
	}()
	clock := time.Now()
	close(start)
	write.Wait()
	close(poke)
	other.Wait()
	out.wall = time.Since(clock)
	close(faults)
	for e := range faults {
		t.Fatal(e)
	}
	if st := q.status(); st.PendingFams != n || st.PendingBytes != int64(n*len(hot)) {
		t.Fatalf("durable acknowledgements not fully represented %d: %+v", mode, st)
	}
	advance.Store(int64(3 * time.Hour))
	scopes, whole, _, ok := q.take()
	if !ok || whole || len(scopes) != n {
		t.Fatalf("scope drain differs: %t %t %d", ok, whole, len(scopes))
	}
	q.finish(scopes, whole, optConverged, 0, &OptSliceReport{})
	if st := q.status(); st.PendingFams != 0 || st.PendingBytes != 0 {
		t.Fatal("did not drain", st)
	}
	for i, path := range paths {
		got, _, e := client.do(http.MethodGet, "/b/"+path, nil)
		if e != nil || sha256.Sum256(got) != sha256.Sum256(bodies[i]) {
			t.Fatal("written bytes failed verification", i, e)
		}
	}
	return out
}
func TestLR10Signed(t *testing.T) {
	n, pairs := 768, 5
	if os.Getenv("LR10_SIGNED_FAST") == "1" {
		n, pairs = 96, 1
	}
	for k := 0; k < pairs; k++ {
		for m := 0; m < 3; m++ {
			arm := uint8((m + k) % 3)
			r := lr10SignedTrial(t, arm, n)
			fmt.Printf("SIGNED,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", k, arm, n, r.wall.Nanoseconds(), lr10SignedPercent(r.put, 50), lr10SignedPercent(r.put, 95), lr10SignedPercent(r.get, 50), lr10SignedPercent(r.get, 95), lr10SignedPercent(r.peek, 50), lr10SignedPercent(r.peek, 95))
		}
	}
}
