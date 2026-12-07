package main

import (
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

type ma391Slot struct {
	file       *packFile
	references int
	age        uint64
	opening    bool
}
type ma391Pool struct {
	mu                          sync.Mutex
	cond                        *sync.Cond
	st                          *packState
	bound                       int
	slots                       map[int32]*ma391Slot
	age                         uint64
	open, existing, peak, waits int
}

func ma391New(st *packState, limit int) *ma391Pool {
	p := &ma391Pool{st: st, bound: limit, slots: make(map[int32]*ma391Slot)}
	p.cond = sync.NewCond(&p.mu)
	return p
}
func (p *ma391Pool) borrow(id int32) (*packFile, error) {
	p.mu.Lock()
	for {
		if s := p.slots[id]; s != nil {
			if s.opening {
				p.waits++
				p.cond.Wait()
				continue
			}
			p.age++
			s.age = p.age
			s.references++
			p.mu.Unlock()
			return s.file, nil
		}
		if len(p.slots) >= p.bound {
			var first *ma391Slot
			var rank int32
			for k, s := range p.slots {
				if !s.opening && s.references == 0 && (first == nil || s.age < first.age) {
					rank, first = k, s
				}
			}
			if first == nil {
				p.waits++
				p.cond.Wait()
				continue
			}
			first.file.Close()
			delete(p.slots, rank)
			p.existing--
		}
		p.age++
		s := &ma391Slot{references: 1, opening: true, age: p.age}
		p.slots[id] = s
		p.mu.Unlock()
		f, e := openPack(p.st.packs[id].path)
		if e == nil && f.body != nil {
			f.Close()
			e = fmt.Errorf("local raw data only")
		}
		p.mu.Lock()
		if e != nil {
			delete(p.slots, id)
		} else {
			s.file = f
			s.opening = false
			p.open++
			p.existing++
			p.peak = max(p.peak, p.existing)
		}
		p.cond.Broadcast()
		p.mu.Unlock()
		if e != nil {
			return nil, e
		}
		return f, nil
	}
}
func (p *ma391Pool) done(id int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.slots[id]
	s.references--
	if s.references == 0 {
		p.cond.Broadcast()
	}
}
func (p *ma391Pool) close(t *testing.T) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.slots {
		if s.opening || s.references != 0 {
			t.Fatal("lease left in pool", s)
		}
		s.file.Close()
	}
	clear(p.slots)
}

type ma391Record struct {
	sum [32]byte
	loc packLoc
}

func TestMA391HotPartitions(t *testing.T) {
	names := strings.Split(os.Getenv("MA388_PACKS"), "|")
	if len(names) < 10 {
		t.Skip("set ordered native pack fixtures")
	}
	st := &packState{}
	var buckets [][]ma391Record
	for i, n := range names {
		info, rs, e := loadPackFile(n)
		if e != nil {
			t.Fatal(e)
		}
		info.path = n
		st.packs = append(st.packs, info)
		var r []ma391Record
		for _, p := range rs {
			if p.codec != packCodecRaw {
				continue
			}
			r = append(r, ma391Record{p.sha, packLoc{off: p.off, stored: p.stored, logical: p.logical, codec: p.codec, pack: int32(i)}})
			if len(r) == 512 {
				break
			}
		}
		if len(r) != 512 {
			t.Fatal("missing native fixture rows")
		}
		buckets = append(buckets, r)
	}
	for _, hot := range []bool{false, true} {
		for _, workers := range []int{1, 8, 32} {
			for round, mode := range []int{0, 8, 14, 24, 24, 14, 8, 0, 14, 24, 8, 0} {
				runtime.GC()
				var opened, live, peak atomic.Int64
				add := func(d int64) {
					x := live.Add(d)
					for y := peak.Load(); x > y; y = peak.Load() {
						if peak.CompareAndSwap(y, x) {
							break
						}
					}
				}
				var p *ma391Pool
				var pinned [10]*packFile
				held := 0
				if mode == 8 {
					p = ma391New(st, 8)
				} else if mode == 14 || mode == 24 {
					p = ma391New(st, 4)
					for j := range 4 {
						r := j
						if mode == 24 {
							r = len(buckets) - 4 + j
						}
						f, e := openPack(st.packs[r].path)
						if e != nil || f.body != nil {
							t.Fatal("invalid local pinned file", e)
						}
						pinned[r] = f
						held++
					}
				}
				first := make(chan struct{})
				fail := make(chan error, workers)
				var group sync.WaitGroup
				start := time.Now()
				for w := range workers {
					group.Add(1)
					go func(w int) {
						defer group.Done()
						<-first
						var own [8]packHandles
						ids := []int32{-1, -1, -1, -1, -1, -1, -1, -1}
						defer func() {
							for i := range own {
								if own[i].f != nil {
									add(-1)
								}
								own[i].close()
							}
						}()
						next := 0
						rng := rand.New(rand.NewSource(int64(390 + w)))
						var proof packProofScratch
						for range 1024 {
							choose := rng.Intn(len(buckets))
							if hot && rng.Intn(10) != 0 {
								choose = rng.Intn(4)
							}
							r := buckets[choose][rng.Intn(512)]
							if f := pinned[r.loc.pack]; f != nil {
								if _, e := st.readPackedRecordFile388(r.sum, r.loc, nil, nil, false, &proof, f); e != nil {
									fail <- e
									return
								}
							} else if p != nil {
								f, e := p.borrow(r.loc.pack)
								if e != nil {
									fail <- e
									return
								}
								_, e = st.readPackedRecordFile388(r.sum, r.loc, nil, nil, false, &proof, f)
								p.done(r.loc.pack)
								if e != nil {
									fail <- e
									return
								}
							} else {
								i := slices.Index(ids, r.loc.pack)
								if i < 0 {
									i = next
									next = (next + 1) % len(ids)
									ids[i] = r.loc.pack
									if own[i].f == nil {
										add(1)
									}
									opened.Add(1)
								}
								if _, e := st.readPackedRecord(r.sum, r.loc, &own[i], nil, false, &proof); e != nil {
									fail <- e
									return
								}
							}
						}
						fail <- nil
					}(w)
				}
				close(first)
				group.Wait()
				us := time.Since(start).Microseconds()
				for range workers {
					if e := <-fail; e != nil {
						t.Fatal(e)
					}
				}
				o, k, waits := opened.Load(), peak.Load(), 0
				if p != nil {
					o, k, waits = int64(p.open+held), int64(p.peak+held), p.waits
					if k > 8 {
						t.Fatal("strict descriptor cap crossed", mode, k)
					}
					p.close(t)
				}
				for _, f := range pinned {
					if f != nil {
						f.Close()
					}
				}
				t.Logf("MA391 hot %t workers %d bound %d round %d verified %d peak %d opens %d waits %d elapsed_us %d", hot, workers, mode, round, workers*1024, k, o, waits, us)
			}
		}
	}
	// Failed opens must release their reservation before a later acquisition.
	broken := &packState{packs: []packInfo{{path: names[0] + ".test-missing"}, {path: names[0]}}}
	p := ma391New(broken, 1)
	if _, e := p.borrow(0); e == nil {
		t.Fatal("missing descriptor unexpectedly opened")
	}
	if _, e := p.borrow(1); e != nil {
		t.Fatal("reference reservation leaked after open failure", e)
	}
	p.done(1)
	p.close(t)
}
