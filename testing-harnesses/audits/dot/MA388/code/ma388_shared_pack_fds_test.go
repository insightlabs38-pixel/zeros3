package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma388Record struct {
	sum [32]byte
	loc packLoc
}
type ma388Once struct {
	once sync.Once
	file *packFile
	err  error
}

func TestMA388SharedRawDescriptors(t *testing.T) {
	paths := strings.Split(os.Getenv("MA388_PACKS"), "|")
	if len(paths) < 10 {
		t.Skip("set list of ten distinct verified raw fixture packs")
	}
	st := &packState{}
	var input []ma388Record
	var prewarm []ma388Record
	for i, path := range paths {
		p, rs, e := loadPackFile(path)
		if e != nil {
			t.Fatal(e)
		}
		p.path = path
		st.packs = append(st.packs, p)
		used := 0
		// Balance packs to exercise a working set beyond the eight-slot FIFO.
		for _, r := range rs {
			if r.codec != packCodecRaw || used == 512 {
				continue
			}
			input = append(input, ma388Record{r.sha, packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: int32(i)}})
			used++
		}
		if used != 512 {
			t.Fatal("fixture insufficient raw records", i, used)
		}
		prewarm = append(prewarm, input[len(input)-1])
	}
	slices.SortFunc(input, func(a, b ma388Record) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	for _, workers := range []int{1, 8, 32} {
		for sample, shared := range []bool{false, true, true, false, false, true} {
			runtime.GC()
			var live, peak, total atomic.Int64
			observe := func(delta int64) {
				x := live.Add(delta)
				for prev := peak.Load(); x > prev; prev = peak.Load() {
					if peak.CompareAndSwap(prev, x) {
						break
					}
				}
			}
			pool := make([]ma388Once, len(st.packs))
			start := make(chan struct{})
			pass := make(chan error, workers)
			var jobs, ready sync.WaitGroup
			ready.Add(workers)
			begin := make(chan struct{})
			for worker := range workers {
				jobs.Add(1)
				go func(w int) {
					defer jobs.Done()
					var proof packProofScratch
					handles := make([]packHandles, 8)
					ids := []int32{-1, -1, -1, -1, -1, -1, -1, -1}
					defer func() {
						for i := range handles {
							if handles[i].f != nil {
								observe(-1)
							}
							handles[i].close()
						}
					}()
					<-start
					next := 0
					rng := rand.New(rand.NewSource(int64(w + 388)))
					read := func(r ma388Record) error {
						if shared {
							x := &pool[r.loc.pack]
							x.once.Do(func() {
								x.file, x.err = openPack(st.packs[r.loc.pack].path)
								if x.err == nil {
									if x.file.body != nil {
										x.err = fmt.Errorf("shared fixture isn't local raw")
									}
									total.Add(1)
									observe(1)
								}
							})
							if x.err != nil {
								return x.err
							}
							if _, e := st.readPackedRecordFile388(r.sum, r.loc, nil, nil, false, &proof, x.file); e != nil {
								return e
							}
						} else {
							j := slices.Index(ids, r.loc.pack)
							if j < 0 {
								j = next
								next = (next + 1) % len(ids)
								if handles[j].f == nil {
									observe(1)
								}
								ids[j] = r.loc.pack
								total.Add(1)
							}
							if _, e := st.readPackedRecord(r.sum, r.loc, &handles[j], nil, false, &proof); e != nil {
								return e
							}
						}
						return nil
					}
					for _, r := range prewarm[:8] {
						if e := read(r); e != nil {
							ready.Done()
							pass <- e
							return
						}
					}
					ready.Done()
					<-begin
					for i := 0; i < 2048; i++ {
						if e := read(input[rng.Intn(len(input))]); e != nil {
							pass <- e
							return
						}
					}
					pass <- nil
				}(worker)
			}
			close(start)
			ready.Wait()
			preloaded := live.Load()
			openedBefore := total.Load()
			at := time.Now()
			close(begin)
			jobs.Wait()
			for i := range pool {
				if pool[i].file != nil {
					pool[i].file.Close()
					observe(-1)
				}
			}
			for range workers {
				if e := <-pass; e != nil {
					t.Fatal(e)
				}
			}
			if live.Load() != 0 || shared && (total.Load() > int64(len(pool)) || preloaded != 8) || !shared && preloaded != int64(workers*8) {
				t.Fatal("descriptor accounting differs", live.Load(), total.Load())
			}
			t.Logf("MA388 workers %d shared %t sample %d verified %d ready_fds %d steady_opens %d peak %d elapsed_us %d", workers, shared, sample, workers*2048, preloaded, total.Load()-openedBefore, peak.Load(), time.Since(at).Microseconds())
		}
	}
}
