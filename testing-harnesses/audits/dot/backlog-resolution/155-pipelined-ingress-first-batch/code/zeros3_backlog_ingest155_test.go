package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type ingest155Pause struct {
	data            []byte
	at, stop        int
	paused          bool
	reached, resume chan struct{}
}

func (r *ingest155Pause) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.at == r.stop && !r.paused {
		r.paused = true
		close(r.reached)
		<-r.resume
	}
	if r.at == len(r.data) {
		return 0, io.EOF
	}
	n := min(len(p), len(r.data)-r.at)
	if !r.paused {
		n = min(n, r.stop-r.at)
	}
	copy(p, r.data[r.at:r.at+n])
	r.at += n
	return n, nil
}
func ingest155Put(s *Store, key string, r io.Reader, n int64, forced, prefill bool) error {
	if prefill {
		p := make([]byte, min(n, 512<<10))
		if _, e := io.ReadFull(r, p); e != nil {
			return e
		} // exact controlled body fixtures
		r = io.MultiReader(bytes.NewReader(p), r)
	}
	done := s.beginOp()
	defer done()
	opt := ingestOptions{size: n, overlapFlush: true}
	var ing ingestResult
	var e error
	if forced {
		ing, e = s.ingestPipelined(r, true, opt)
	} else {
		ing, e = s.ingestStream(r, true, opt)
	}
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func ingest155Exact(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	obj, e := s.lookupObject("b", key)
	if e != nil {
		t.Fatal(e)
	}
	sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(sm, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	h := sha256.New()
	var got int64
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(p)
		got += int64(len(p))
	}
	sum := sha256.Sum256(want)
	if got != int64(len(want)) || !bytes.Equal(h.Sum(nil), sum[:]) {
		t.Fatal("exact served bytes")
	}
}

func TestBacklogIngest155(t *testing.T) {
	if runtime.GOMAXPROCS(0) != 2 {
		t.Fatal("run with GOMAXPROCS=2")
	}
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	a, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{8 << 20, 16 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			for rep := 0; rep < 4; rep++ {
				modes := []string{"alone", "paused-stock", "paused-direct", "overlap-stock", "overlap-direct", "alone-prefill", "paused-prefill", "overlap-prefill"}
				for k := range modes {
					mode := modes[(k+rep)%len(modes)]
					t.Run(fmt.Sprintf("%d/%s", rep, mode), func(t *testing.T) {
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						if s.segFor(ingestOptions{size: int64(size)}) || int64(size) < ingestAblate.pipeMin() {
							t.Fatal("fixture not pipeline eligible")
						}
						var pause *ingest155Pause
						var done chan error
						resumed, joined := false, false
						prefill := mode == "alone-prefill" || mode == "paused-prefill" || mode == "overlap-prefill"
						if mode != "alone" && mode != "alone-prefill" {
							pause = &ingest155Pause{data: b[:size], stop: 128 << 10, reached: make(chan struct{}), resume: make(chan struct{})}
							done = make(chan error, 1)
							go func() { done <- ingest155Put(s, "slow", pause, int64(size), false, prefill) }()
							defer func() {
								if !resumed {
									close(pause.resume)
								}
								if !joined {
									<-done
								}
							}()
							select {
							case <-pause.reached:
							case <-time.After(5 * time.Second):
								t.Fatal("slow pause not reached")
							}
							if !prefill && (len(pipeSlots) != 1 || cap(pipeSlots) != 1) || prefill && len(pipeSlots) != 0 {
								t.Fatalf("native slot occupancy %d/%d prefill=%v", len(pipeSlots), cap(pipeSlots), prefill)
							}
						}
						runtime.GC()
						var ma, mb runtime.MemStats
						runtime.ReadMemStats(&ma)
						at, cpu := time.Now(), heat93CPU()
						if mode == "overlap-stock" || mode == "overlap-direct" || mode == "overlap-prefill" {
							close(pause.resume)
							resumed = true
						}
						forced := mode == "paused-direct" || mode == "overlap-direct"
						e = ingest155Put(s, "fast", bytes.NewReader(a[:size]), int64(size), forced, prefill)
						wall, used := time.Since(at), heat93CPU()-cpu
						runtime.ReadMemStats(&mb)
						if e != nil {
							t.Fatal(e)
						}
						if pause != nil {
							if !resumed {
								close(pause.resume)
								resumed = true
							}
							e = <-done
							joined = true
							if e != nil {
								t.Fatal(e)
							}
						}
						if len(pipeSlots) != 0 {
							t.Fatal("slot not released")
						}
						heat93Verify(t, s)
						ingest155Exact(t, s, "fast", a[:size])
						if pause != nil {
							ingest155Exact(t, s, "slow", b[:size])
						}
						t.Logf("mode=%s rep=%d bytes=%d fast_wall=%s process_CPU=%s allocation=%d", mode, rep, size, wall, used, mb.TotalAlloc-ma.TotalAlloc)
					})
				}
			}
		})
	}
}
