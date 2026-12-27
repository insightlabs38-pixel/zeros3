package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type mergeSource2246 struct {
	c        *streamStateClient
	ctx      context.Context
	r        stateRun
	ix       *stateRunIndex
	rawIndex []byte
	h        hash.Hash
	budget   int64
	bi       int
	window   []byte
	windowAt int64
	ents     [][2][]byte
	at       int
	done     bool
	last     []byte
	seen     int64
}

func openMergeSource2246(ctx context.Context, c *streamStateClient, r stateRun, budget int64) (*mergeSource2246, error) {
	if r.Size <= 0 || r.IndexAt < int64(len(stateRunMagic)) || r.IndexAt > r.Size {
		return nil, errStateRun
	}
	h, _, ok, e := c.get(ctx, c.runKey(r), 0, int64(len(stateRunMagic)))
	if e != nil {
		return nil, e
	}
	if !ok || string(h) != stateRunMagic {
		return nil, errStateRun
	}
	raw, _, ok, e := c.get(ctx, c.runKey(r), r.IndexAt, r.Size-r.IndexAt)
	if e != nil {
		return nil, e
	}
	if !ok {
		return nil, errStateRun
	}
	ix, e := parseStateRunIndex(r, raw)
	if e != nil {
		return nil, e
	}
	hh := sha256.New()
	hh.Write(h)
	return &mergeSource2246{c: c, ctx: ctx, r: r, ix: ix, rawIndex: raw, h: hh, budget: budget}, nil
}
func (s *mergeSource2246) finish() error {
	if s.done {
		return nil
	}
	if s.seen != s.r.Entries {
		return errStateRun
	}
	if s.r.IDs > 0 {
		b, _, ok, e := s.c.get(s.ctx, s.c.runKey(s.r), s.r.SetAt, s.r.IndexAt-s.r.SetAt)
		if e != nil {
			return e
		}
		if !ok {
			return errStateRun
		}
		if e = s.ix.parseSet(b); e != nil {
			return e
		}
		s.h.Write(b)
		// The source ID set isn't needed by the merge; avoid retaining it.
		s.ix.idVals = nil
	}
	s.h.Write(s.rawIndex)
	if fmt.Sprintf("%x", s.h.Sum(nil)) != s.r.Sum {
		return errStateRun
	}
	s.done = true
	s.window = nil
	return nil
}
func (s *mergeSource2246) next() ([]byte, []byte, error) {
	for s.at >= len(s.ents) {
		if s.bi >= len(s.ix.blocks) {
			return nil, nil, s.finish()
		}
		r := s.ix.blocks[s.bi]
		if s.window == nil || r.off < s.windowAt || r.off+r.size > s.windowAt+int64(len(s.window)) {
			end := r.off + r.size
			for j := s.bi + 1; j < len(s.ix.blocks); j++ {
				b := s.ix.blocks[j]
				if b.off+b.size-r.off > s.budget {
					break
				}
				end = b.off + b.size
			}
			b, _, ok, e := s.c.get(s.ctx, s.c.runKey(s.r), r.off, end-r.off)
			if e != nil {
				return nil, nil, e
			}
			if !ok || int64(len(b)) != end-r.off {
				return nil, nil, errStateRun
			}
			s.h.Write(b)
			s.window, s.windowAt = b, r.off
		}
		block := s.window[r.off-s.windowAt : r.off-s.windowAt+r.size]
		if sha256.Sum256(block) != r.sum {
			return nil, nil, errStateRun
		}
		s.ents, s.at = s.ents[:0], 0
		s.bi++
		s.c.stats.BlocksRead++
		if e := stateBlockEntries(block, func(k, v []byte) error {
			if len(s.ents) == 0 && !bytes.Equal(k, r.first) || s.last != nil && bytes.Compare(k, s.last) <= 0 {
				return errStateRun
			}
			s.last = append(s.last[:0], k...)
			s.ents = append(s.ents, [2][]byte{k, v})
			s.seen++
			return nil
		}); e != nil {
			return nil, nil, e
		}
		if len(s.ents) == 0 {
			return nil, nil, errStateRun
		}
	}
	x := s.ents[s.at]
	return x[0], x[1], nil
}
func mergeBounded2246(ctx context.Context, c *streamStateClient, sp *StreamStateSpec, runs []stateRun, gen uint64, budget int64) (stateRun, error) {
	srcs := make([]*mergeSource2246, len(runs))
	for i, r := range runs {
		s, e := openMergeSource2246(ctx, c, r, budget)
		if e != nil {
			return stateRun{}, e
		}
		srcs[i] = s
	}
	w := newStateRunWriter()
	for {
		var low []byte
		for _, s := range srcs {
			k, _, e := s.next()
			if e != nil {
				return stateRun{}, e
			}
			if k != nil && (low == nil || bytes.Compare(k, low) < 0) {
				low = k
			}
		}
		if low == nil {
			break
		}
		low = bytes.Clone(low)
		var val []byte
		for i := len(srcs) - 1; i >= 0; i-- {
			s := srcs[i]
			k, v, e := s.next()
			if e != nil {
				return stateRun{}, e
			}
			if k != nil && bytes.Equal(k, low) {
				if val == nil {
					val = v
				} else {
					val, e = stateMerge(sp, low, val, v)
					if e != nil {
						return stateRun{}, e
					}
				}
				s.at++
			}
		}
		if e := w.add(low, val); e != nil {
			return stateRun{}, e
		}
	}
	b, r := w.finish()
	r.Written = gen
	if e := c.putRun(ctx, b, r); e != nil {
		return stateRun{}, e
	}
	c.stats.RunsMerged += len(runs)
	return r, nil
}
func TestBacklogMergeWindowSensitivity2271(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var lines [][]byte
	sourceRoot := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	stop := fmt.Errorf("enough")
	e := filepath.WalkDir(sourceRoot, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		r := bufio.NewScanner(f)
		r.Buffer(make([]byte, 4096), 1<<20)
		for r.Scan() {
			lines = append(lines, bytes.Clone(r.Bytes()))
			if len(lines) >= 850000 {
				return stop
			}
		}
		return r.Err()
	})
	if e != nil && e != stop {
		t.Fatal(e)
	}
	if len(lines) < 800000 {
		t.Fatal("actual source population", len(lines))
	}

	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2246"))
	cred := Credentials{AccessKeyID: "LOCAL2246", SecretAccessKey: "NativeStateBoundedMerge"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	for _, kind := range []string{"latest"} {
		t.Run(kind, func(t *testing.T) {
			sp := &StreamStateSpec{Kind: kind, Key: "line", Order: "time", ID: "id"}
			if kind == "window" {
				sp.Width = 100
				sp.Order = ""
			}
			client := func() *streamStateClient {
				sc, e := newStreamClient(cfg, "s3://state2246/"+kind)
				must(e)
				c, e := newStreamStateClient(sc, "actual")
				must(e)
				return c
			}
			init := client()
			var runs []stateRun
			const count = 400000
			for gen := 0; gen < 3; gen++ {
				w := newStateRunWriter()
				base := gen * 200000
				for i := base; i < base+count; i++ {
					k := []byte(fmt.Sprintf("i%08d", i))
					must(w.add(k, binary.AppendUvarint(nil, uint64(i+gen*count))))
				}
				for i := base; i < base+count; i++ {
					line := lines[(i+gen*137)%len(lines)]
					if kind == "latest" {
						k := []byte(fmt.Sprintf("k%08d", i))
						l := stateLatest{off: int64(i + gen*count), time: int64(i + gen*17), del: i%31 == 0, val: line}
						must(w.add(k, l.encode()))
					} else {
						k := stateWindowKey(int64(i/100)*100, []byte(fmt.Sprintf("%08d", i)))
						v, ok := parseStateDec([]byte(fmt.Sprint(len(line))))
						if !ok {
							t.Fatal("decimal")
						}
						a := stateWindow{count: 1}
						a.addValue(&v)
						must(w.add(k, a.encode()))
					}
				}
				b, r := w.finish()
				r.Written = uint64(gen + 1)
				must(init.putRun(ctx, b, r))
				runs = append([]stateRun{r}, runs...)
			}
			// Same exact index/block/set bytes with a false whole-run identity
			// must not reach output publication. The scratch object is
			// intentionally named by an incorrect receipt for this control.
			bad := runs[0]
			_, source, e := init.whole(ctx, bad)
			must(e)
			bad.Sum = fmt.Sprintf("%x", sha256.Sum256([]byte("incorrect whole run identity")))
			_, e = init.put(ctx, init.runKey(bad), source, nil)
			must(e)
			control := client()
			if _, e = mergeBounded2246(ctx, control, sp, []stateRun{bad}, 99, 512<<10); e == nil || control.stats.RunsWritten != 0 {
				t.Fatal("wrong whole source receipt published", e, control.stats)
			}

			source = nil
			init = nil
			runtime.GC()
			var original stateRun
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 4; j++ {
					arm := (rep + j) % 4
					t.Run(fmt.Sprintf("%d-%d", rep, arm), func(t *testing.T) {
						c := client()
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						peak := before.HeapAlloc
						stop := make(chan struct{})
						var wg sync.WaitGroup
						wg.Add(1)
						go func() {
							defer wg.Done()
							tk := time.NewTicker(time.Millisecond)
							defer tk.Stop()
							for {
								select {
								case <-stop:
									return
								case <-tk.C:
									var m runtime.MemStats
									runtime.ReadMemStats(&m)
									peak = max(peak, m.HeapAlloc)
								}
							}
						}()
						start := time.Now()
						var r stateRun
						var e error
						if arm == 0 {
							r, e = c.merge(ctx, sp, runs, 10)
						} else {
							r, e = mergeBounded2246(ctx, c, sp, runs, 10, []int64{0, 4 << 20, 8 << 20, 16 << 20}[arm])
						}
						elapsed := time.Since(start)
						close(stop)
						wg.Wait()
						runtime.ReadMemStats(&after)
						peak = max(peak, after.HeapAlloc)
						must(e)
						if original.Sum == "" {
							original = r
						} else if r != original {
							t.Fatal("exact serialized run identity", r, original)
						}
						_, body, e := c.whole(ctx, r)
						must(e)
						if fmt.Sprintf("%x", sha256.Sum256(body)) != original.Sum {
							t.Fatal("actual output bytes")
						}
						t.Logf("actual %s arm=%d rep=%d exact bytes=%d entries=%d requests=%d state_bytes=%d peak_extra=%d alloc=%d wall=%s", kind, arm, rep, r.Size, r.Entries, c.stats.Requests-1, c.stats.StateBytes-int64(len(body)), peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
					})
				}
			}
		})
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
