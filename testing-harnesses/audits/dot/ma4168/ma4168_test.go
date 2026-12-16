package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var ma4168Mode atomic.Int32

type ma4168Touch struct {
	id   [32]byte
	off  int64
	size int
}
type ma4168Source struct {
	*storeRepSource
	touches []ma4168Touch
}

func (s *ma4168Source) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	s.touches = append(s.touches, ma4168Touch{id, off, len(p)})
	return s.storeRepSource.ReadAt(id, p, off)
}

func TestMA4168ModelRecipeRange(t *testing.T) {
	defer ma4168Mode.Store(0)
	for _, name := range []string{"bert", "llama", "t5"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_MA4168_DIR"), "data", name+".safetensors"))
			mustOK(t, err)
			l := newRepLab(t, repModePrefer)
			key := name + ".safetensors"
			l.put(key, data)
			l.offline(func() {})
			entry, _ := l.manifest(key)
			root := repMustRoot(t, l.s, entry.manifestUUID)
			src := &ma4168Source{storeRepSource: l.s.newRepSource(root.Descs, nil)}
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(8 << 20)}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			r, e := repMDparseModelRecipe(c.Rep)
			mustOK(t, e)
			if len(r.Ops) < 20 || len(r.Names) < 20 {
				t.Fatalf("fixture lacks genuine dense names: %d/%d", len(r.Ops), len(r.Names))
			}
			pos := int64(0)
			queries := [][2]int64{{0, 0}, {0, 1}, {int64(len(data)), 0}, {17, 64}, {int64(len(data)) / 2, 4096}, {int64(len(data)) - 4096, 4096}, {int64(len(data)) / 3, 128 << 10}}
			for i, o := range r.Ops {
				if i%max(1, len(r.Ops)/12) == 0 && pos > 0 && pos < int64(len(data))-64 {
					queries = append(queries, [2]int64{pos - 1, 64})
				}
				pos += o.Size
			}
			// Fill the same authenticated representation-object cache for each measured arm.
			ma4168Mode.Store(0)
			for _, q := range queries {
				c, e = env.open(root.Rep)
				mustOK(t, e)
				_, e = repMDReadModelRange(c, q[0], q[1])
				mustOK(t, e)
			}
			var trace []ma4168Touch
			var charges [][3]int64
			for mode := range int32(3) {
				ma4168Mode.Store(mode)
				src.touches = nil
				tchs := make([][3]int64, 0, len(queries))
				for _, q := range queries {
					c, e = env.open(root.Rep)
					mustOK(t, e)
					got, e := repMDReadModelRange(c, q[0], q[1])
					mustOK(t, e)
					if !bytes.Equal(got, data[q[0]:q[0]+q[1]]) {
						t.Fatal("model range changed", mode, q)
					}
					w := c.decodeWork()
					tchs = append(tchs, [3]int64{w.steps.Load(), w.metadata.Load(), w.bytes.Load()})
				}
				if mode == 0 {
					trace = slices.Clone(src.touches)
					charges = tchs
				} else if !slices.Equal(trace, src.touches) || !slices.Equal(charges, tchs) {
					t.Fatal("changed source calls or budgets", mode, len(trace), len(src.touches))
				}
			}
			// Every variant must parse the invalid tail and enforce the same work limit before touching source.
			for mode := range int32(3) {
				ma4168Mode.Store(mode)
				for kind := range 2 {
					c, e = env.open(root.Rep)
					mustOK(t, e)
					if kind == 0 {
						r2 := *c.Rep
						r2.Recipe = append(bytes.Clone(c.Rep.Recipe), 0)
						c.Rep = &r2
					} else {
						c.decodeWork().steps.Store(1 << 20)
					}
					src.touches = nil
					wantErr := errRepCorrupt
					if kind == 1 {
						wantErr = errRepLimit
					}
					if _, e = repMDReadModelRange(c, 0, 32); !errors.Is(e, wantErr) || len(src.touches) != 0 {
						t.Fatalf("bad tail/limit did not fail before I/O mode=%d kind=%d err=%v calls=%d", mode, kind, e, len(src.touches))
					}
				}
			}
			signed := gf2SignedReader(t, &authLab{t: t, dir: l.dir, s: l.s})
			rounds := 6
			if testRace {
				rounds = 1
			}
			for _, work := range []string{"small", "wide"} {
				for round := range rounds {
					for order := range 3 {
						mode := (round + order) % 3
						ma4168Mode.Store(int32(mode))
						var stats0, stats1 runtime.MemStats
						var calls int
						runtime.ReadMemStats(&stats0)
						begin := time.Now()
						for _, q := range queries {
							if q[1] == 0 || (work == "small") != (q[1] <= 4096) {
								continue
							}
							off, n := int(q[0]), int(q[1])
							if !bytes.Equal(signed(key, off, n), data[off:off+n]) {
								t.Fatal("signed range", mode, q)
							}
							calls++
						}
						elapsed := time.Since(begin)
						runtime.ReadMemStats(&stats1)
						t.Logf("MA4168 signed family=%s work=%s round=%d mode=%d calls=%d alloc=%d malloc=%d ns=%d", name, work, round, mode, calls, stats1.TotalAlloc-stats0.TotalAlloc, stats1.Mallocs-stats0.Mallocs, elapsed.Nanoseconds())
					}
				}
			}
			t.Logf("MA4168 exact: family=%s ops=%d names=%d ranges=%d touch_calls=%d", name, len(r.Ops), len(r.Names), len(queries), len(trace))
		})
	}
}
