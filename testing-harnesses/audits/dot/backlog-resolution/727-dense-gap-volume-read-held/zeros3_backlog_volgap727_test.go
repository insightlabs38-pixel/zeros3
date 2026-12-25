package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var backlog716Enable atomic.Bool
var backlog716Calls, backlog716Ranges atomic.Int64

func backlog716Eligible(b *volBase, p []byte, off int64, need [][2]int64) bool {
	if len(need) < 8 || len(p) == 0 || int64(len(p)) > volReadWindow || off+int64(len(p)) > b.rd.root.Size {
		return false
	}
	bs := b.rd.view.geo.block()
	if len(p) < 256<<10 || int64(len(need))*bs*4 < int64(len(p)) {
		return false
	}
	if off&(bs-1) != 0 || int64(len(p))&(bs-1) != 0 || off/volReadWindow != (off+int64(len(p))-1)/volReadWindow {
		return false
	}
	for _, r := range need {
		if r[0]&(bs-1) != 0 || r[1]&(bs-1) != 0 {
			return false
		}
	}
	return true
}
func backlog716Read(b *volBase, p []byte, off int64, need [][2]int64) error {
	v := &b.rd.view
	bl := v.geo.blockLog
	defer b.rd.s.beginRead()()
	b0, b1 := uint64(off>>bl), uint64((off+int64(len(p)))>>bl)
	rows, e := v.rows(b0, b1)
	if e != nil {
		return e
	}
	// Already copied staged bytes remain untouched. Only missing intervals are
	// initialized to zero; selected base data rows overlay those intervals.
	for _, r := range need {
		clear(p[r[0]-off : r[1]-off])
	}
	var selected []volRow
	j := 0
	for _, r := range rows {
		if r.kind != volData {
			continue
		}
		for j < len(need) && uint64(need[j][1]>>bl) <= r.start {
			j++
		}
		for k := j; k < len(need); k++ {
			a, z := uint64(need[k][0]>>bl), uint64(need[k][1]>>bl)
			if a >= r.end() {
				break
			}
			if lo, hi := max(a, r.start), min(z, r.end()); lo < hi {
				selected = append(selected, r.part(lo, hi))
			}
		}
	}
	backlog716Calls.Add(1)
	backlog716Ranges.Add(int64(len(need)))
	return volume716ReadBlocks(v, p, b0, selected)
}
func volume716ReadBlocks(v *volView, p []byte, b0 uint64, rows []volRow) error {
	type piece struct {
		src, n, dst int64 // src: in the stream of chunks
	}

	sm := &servedManifest{}
	var pieces []piece
	total, sorted := int64(0), true
	for i := range rows {
		r := &rows[i]
		if r.kind != volData {
			continue
		}
		o, n := int64(r.start-b0)<<v.geo.blockLog, r.bytes()
		k := len(sm.ends)
		if !r.whole() { // its other parts are near, if any
			for j := k - 1; j >= max(0, k-8); j-- {
				if sm.sum(j) == r.sum {
					k = j
					break
				}
			}
		}
		if k == len(sm.ends) {
			total += int64(r.clen)
			sm.sums, sm.ends = append(sm.sums, r.sum[:]...), append(sm.ends, total)
		}
		x := piece{sm.start(k) + int64(r.off), n, o}
		sorted = sorted && (len(pieces) == 0 || pieces[len(pieces)-1].src <= x.src)
		pieces = append(pieces, x)
	}
	if len(pieces) == 0 {
		return nil
	}
	if !sorted {
		slices.SortStableFunc(pieces, func(a, b piece) int { return cmp.Compare(a.src, b.src) })
	}
	end := int64(0)
	for _, x := range pieces {
		end = max(end, x.src+x.n)
	}
	sm.man.TotalLength = total
	at := pieces[0].src
	rd := v.s.newStreamReader(sm, byteRange{start: at, end: end - 1})
	defer rd.close()
	for at < end {
		d, err := rd.next()
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return err
		}
		to := at + int64(len(d))
		for i := range pieces {
			x := &pieces[i]
			if x.src >= to {
				break
			}
			if lo, hi := max(x.src, at), min(x.src+x.n, to); lo < hi {
				copy(p[x.dst+lo-x.src:], d[lo-at:hi-at])
			}
		}
		for at = to; len(pieces) > 0 && pieces[0].src+pieces[0].n <= at; pieces = pieces[1:] {
		}
	}
	return nil
}

func TestBacklogNativeVolumeGap727(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_727_ROOT")
	for _, src := range []string{filepath.Join(root, "fused684-study/qkv.safetensors"), filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")} {
		raw, e := os.ReadFile(src)
		if e != nil || len(raw) < 1<<20 {
			t.Fatal(e)
		}
		for _, block := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(src), block), func(t *testing.T) {
				const total = 8 << 20
				wantBase := make([]byte, total)
				for at := 0; at < total; at += 1 << 20 {
					from := at * 3 % (len(raw) - (1 << 20) + 1)
					copy(wantBase[at:at+(1<<20)], raw[from:from+(1<<20)])
				}
				dir := filepath.Join(t.TempDir(), "store")
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				v, e := s.VolumeCreate(total, VolumeGeometry{Block: block})
				if e != nil {
					t.Fatal(e)
				}
				d, e := s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{7, 2, 7})
				if e != nil {
					t.Fatal(e)
				}
				if n, e := d.WriteAt(wantBase, 0); e != nil || n != len(wantBase) {
					t.Fatal(n, e)
				}
				base, _, e := d.Publish()
				if e != nil {
					t.Fatal(e)
				}
				if e = d.Close(); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				for _, profile := range []string{"alternate", "clustered"} {
					for _, request := range []int{64 << 10, 256 << 10, 1 << 20, 4 << 20} {
						for rep := 0; rep < 2; rep++ {
							for a := 0; a < 2; a++ {
								candidate := (a+rep)%2 == 1
								func() {
									s, e := OpenStore(dir)
									if e != nil {
										t.Fatal(e)
									}
									defer s.Close()
									fork, e := s.VolumeFork(base.Volume, base.Gen)
									if e != nil {
										t.Fatal(e)
									}
									d, e := s.VolumeOpenSession(fork.Volume, fork.Gen, [16]byte{7, 2, 8})
									if e != nil {
										t.Fatal(e)
									}
									defer d.Close()
									want := bytes.Clone(wantBase)
									for at := 0; at < 4<<20; at += block {
										i := at / block
										use := i%2 == 0
										if profile == "clustered" {
											use = i%8 < 2
										}
										if !use {
											continue
										}
										if i%3 == 0 {
											if e = d.Discard(int64(at), int64(block)); e != nil {
												t.Fatal(e)
											}
											clear(want[at : at+block])
										} else if i%3 == 1 {
											if e = d.WriteZeroes(int64(at), int64(block)); e != nil {
												t.Fatal(e)
											}
											clear(want[at : at+block])
										} else {
											from := i * 17921 % (len(raw) - block + 1)
											copy(want[at:at+block], raw[from:from+block])
											if n, e := d.WriteAt(want[at:at+block], int64(at)); e != nil || n != block {
												t.Fatal(n, e)
											}
										}
									}
									backlog716Enable.Store(candidate)
									defer backlog716Enable.Store(false)
									backlog716Calls.Store(0)
									backlog716Ranges.Store(0)
									out := make([]byte, request)
									runtime.GC()
									var x, y, z runtime.MemStats
									runtime.ReadMemStats(&x)
									start := time.Now()
									n, e := d.ReadAt(out, 0)
									if e != nil || n != request || !bytes.Equal(out, want[:n]) {
										t.Fatal("first reopened process exact", n, e)
									}
									first := time.Since(start)
									runtime.ReadMemStats(&y)
									start = time.Now()
									for q := 0; q < 8; q++ {
										off := q * 17011 % (max(1, (4<<20)-request+1)) / block * block
										n, e := d.ReadAt(out, int64(off))
										if e != nil || n != request || !bytes.Equal(out, want[off:off+n]) {
											t.Fatal("warm exact", off, n, e)
										}
									}
									warm := time.Since(start)
									runtime.ReadMemStats(&z)
									calls, ranges := backlog716Calls.Load(), backlog716Ranges.Load()
									eligible := candidate && profile == "alternate" && request >= 256<<10 && request/(2*block) >= 8
									if eligible != (calls > 0) {
										t.Fatal("density gate", profile, block, request, candidate, calls)
									}
									t.Logf("gap727 source=%s block=%d profile=%s request=%d rep=%d candidate=%v first_ns=%d warm_ns=%d first_alloc=%d warm_alloc=%d selected=%d ranges=%d", filepath.Base(src), block, profile, request, rep, candidate, first.Nanoseconds(), warm.Nanoseconds(), y.TotalAlloc-x.TotalAlloc, z.TotalAlloc-y.TotalAlloc, calls, ranges)
									backlog716Enable.Store(false)
									r, _, e := d.Publish()
									if e != nil {
										t.Fatal(e)
									}
									if e = d.Close(); e != nil {
										t.Fatal(e)
									}
									rd, e := s.VolumeOpenReader(fork.Volume, r.Gen)
									if e != nil {
										t.Fatal(e)
									}
									defer rd.Close()
									b := make([]byte, 1<<20)
									for off := 0; off < total; off += len(b) {
										n, e := rd.ReadAt(b, int64(off))
										if e != nil || n != len(b) || !bytes.Equal(b, want[off:off+n]) {
											t.Fatal("final exact", off, n, e)
										}
									}
								}()
							}
						}
					}
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				old, e := s.VolumeOpenReader(base.Volume, base.Gen)
				if e != nil {
					t.Fatal(e)
				}
				defer old.Close()
				p := make([]byte, total)
				if n, e := old.ReadAt(p, 0); e != nil || n != total || !bytes.Equal(p, wantBase) {
					t.Fatal("base unchanged", n, e)
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal(v, e)
				}
			})
		}
	}
}
