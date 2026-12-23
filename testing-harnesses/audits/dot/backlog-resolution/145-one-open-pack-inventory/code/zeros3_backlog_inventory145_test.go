package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Test-only alternative to the footer sizing pass plus exact index scan.
// Keep all structural/index/repeat/name checks, allocate one slice per pack.
// This prices the duplicate arena and number of opens, not a native policy.
func inv145Load(w *packIndexWorker, p packInventoryFile, idx uint32, allocate func(int) []locRec, scratch *[]byte) (packInfo, []locRec, error) {
	f, e := openPack(p.path)
	if e != nil {
		return packInfo{}, nil, e
	}
	defer f.Close()
	size, e := f.Seek(0, io.SeekEnd)
	if e != nil {
		return packInfo{}, nil, e
	}
	if w.br == nil {
		w.br = bufio.NewReaderSize(nil, 256<<10)
	}
	info := packInfo{path: p.path, size: size, tier: p.t}
	var out []locRec
	var input io.ReaderAt = f
	if scratch != nil && f.body == nil && size >= packHeaderSize+packFooterSize && size <= 16<<10 {
		if cap(*scratch) < int(size) {
			*scratch = make([]byte, 16<<10)
		}
		buf := (*scratch)[:int(size)]
		if n, err := f.ReadAt(buf, 0); n == len(buf) && err == nil {
			input = bytes.NewReader(buf)
		}
	}
	sum, e := scanPackLayout(input, size, w.br, func(n uint64) { info.records = int(n); out = allocate(int(n)); w.seen.reset(n) }, func(i uint64, r *packEntry) error {
		info.v2 = r.v2
		out[i].set(r, idx, p.t)
		w.seen.add(&r.sha)
		info.count(r)
		return nil
	})
	if e == nil {
		e = w.seen.check(info.records, func(i int) *[32]byte { return &out[i].sum })
	}
	if e != nil {
		return packInfo{}, nil, e
	}
	var id [64]byte
	hex.Encode(id[:], sum[:])
	name, ok := strings.CutSuffix(filepath.Base(p.path), packFileSuffix)
	if !ok || name != string(id[:]) {
		return packInfo{}, nil, fmt.Errorf("pack: file name does not match footer id %s", id[:])
	}
	info.id = name
	if info.presetDict {
		out = out[1 : len(out)-1]
	}
	return info, out, nil
}

type inv145Worker struct {
	packIndexWorker
	slab    []locRec
	scratch []byte
}

func (w *inv145Worker) allocate(n int, arena bool) []locRec {
	if !arena || n > 4096 {
		return make([]locRec, n)
	}
	if len(w.slab) < n {
		w.slab = make([]locRec, 4096)
	}
	a := w.slab[:n:n]
	w.slab = w.slab[n:]
	return a
}
func inv145Single(files []packInventoryFile, arena, prefetch bool) (*packState, error) {
	type part struct {
		info    packInfo
		records []locRec
		err     error
	}
	parts := make([]part, len(files))
	parallelForState(len(files), maintWorkers(), 4, func() *inv145Worker { return &inv145Worker{} }, func(*inv145Worker) {}, func(w *inv145Worker, i int) {
		var scratch *[]byte
		if prefetch {
			scratch = &w.scratch
		}
		parts[i].info, parts[i].records, parts[i].err = inv145Load(&w.packIndexWorker, files[i], uint32(i), func(n int) []locRec { return w.allocate(n, arena) }, scratch)
	})
	total := 0
	for _, p := range parts {
		if p.err == nil {
			total += len(p.records)
		}
	}
	if uint64(total) >= uint64(^uint32(0)) {
		return nil, fmt.Errorf("locator records exceed capacity")
	}
	recs := make([]locRec, 0, total)
	st := &packState{packs: make([]packInfo, 0, len(files))}
	for i, p := range parts {
		if p.err != nil {
			name := files[i].name
			if files[i].t != tierHot {
				name = files[i].t.String() + "/" + name
			}
			st.bad = append(st.bad, packProblem{name: name, err: p.err})
			continue
		}
		idx := uint32(len(st.packs))
		if idx >= packIdxMask {
			return nil, fmt.Errorf("too many packs")
		}
		st.packs = append(st.packs, p.info)
		for _, r := range p.records {
			if idx != uint32(i) {
				r.pack = uint32(files[i].t)<<packIdxBits | idx
			}
			recs = append(recs, r)
		}
		parts[i].records = nil
	}
	st.index(recs)
	return st, nil
}
func inv145Fixture(t *testing.T, root string, counts []int, rows [][]byte) ([]packInventoryFile, [][32]byte) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var files []packInventoryFile
	var sums [][32]byte
	at := 0
	for i, n := range counts {
		b, e := s.newPackBuilder(tierHot, nil, n)
		if e != nil {
			t.Fatal(e)
		}
		for j := 0; j < n; j++ {
			row := rows[at%len(rows)]
			if i > 0 && i%7 == 0 && j == 0 && n > 1 {
				row = rows[(at-n)%len(rows)]
			} // real cross-pack duplicate, not within-pack
			at++
			h := sha256.Sum256(row)
			b.Add(h, row)
			sums = append(sums, h)
		}
		p, _, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, _, e := verifyPackFile(p)
		if e != nil {
			t.Fatal(e)
		}
		dest := filepath.Join(root, info.id+packFileSuffix)
		if _, e = os.Stat(dest); e == nil {
			t.Fatalf("duplicate pack fixture %d", i)
		}
		if e = os.Rename(p, dest); e != nil {
			t.Fatal(e)
		}
		files = append(files, packInventoryFile{t: tierHot, path: dest, name: filepath.Base(dest)})
	}
	slices.SortFunc(files, func(a, b packInventoryFile) int { return strings.Compare(a.name, b.name) })
	return files, sums
}
func inv145Check(t *testing.T, want, got *packState, sums [][32]byte) {
	t.Helper()
	if !reflect.DeepEqual(want.packs, got.packs) || !reflect.DeepEqual(want.clash, got.clash) || len(want.bad) != len(got.bad) {
		t.Fatalf("metadata mismatch %d/%d", len(want.packs), len(got.packs))
	}
	for i := range want.bad {
		if want.bad[i].name != got.bad[i].name || want.bad[i].err.Error() != got.bad[i].err.Error() {
			t.Fatal("bad inventory differs")
		}
	}
	for _, sum := range sums {
		a, ok := want.lookup(sum)
		b, found := got.lookup(sum)
		if ok != found || a != b {
			t.Fatalf("locator differs %x", sum)
		}
	}
}
func TestBacklogInventory145(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for _, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		p, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+1024 <= len(p); off += 1024 {
			q := p[off : off+1024]
			h := sha256.Sum256(q)
			if !seen[h] {
				rows = append(rows, q)
				seen[h] = true
			}
		}
	}
	if len(rows) < 8000 {
		t.Fatalf("not enough unique real rows %d", len(rows))
	}
	inv145Panel(t, rows, []inv145Lane{{"tiny", 1600, 1}, {"medium", 800, 8}, {"dense", 100, 64}})
}

type inv145Lane struct {
	name     string
	packs, n int
}

func TestBacklogInventory145Scale(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	p, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	var rows [][]byte
	for off := 0; off+64 <= len(p) && len(rows) < 150000; off += 64 {
		q := p[off : off+64]
		h := sha256.Sum256(q)
		if !seen[h] {
			rows = append(rows, q)
			seen[h] = true
		}
	}
	if len(rows) < 128000 {
		t.Fatalf("real unique rows %d", len(rows))
	}
	inv145Panel(t, rows, []inv145Lane{{"scale-tiny", 8000, 1}, {"scale-dense", 1000, 128}})
}
func inv145Panel(t *testing.T, rows [][]byte, lanes []inv145Lane) {
	for _, lane := range lanes {
		t.Run(lane.name, func(t *testing.T) {
			counts := make([]int, lane.packs)
			for i := range counts {
				counts[i] = lane.n
			}
			files, sums := inv145Fixture(t, t.TempDir(), counts, rows)
			want, e := loadPackInventory(slices.Clone(files))
			if e != nil {
				t.Fatal(e)
			}
			got, e := inv145Single(files, false, false)
			if e != nil {
				t.Fatal(e)
			}
			inv145Check(t, want, got, sums)
			for i := 0; i < 6; i++ {
				modes := []string{"native", "single", "arena", "prefetch"}
				for k := range modes {
					mode := modes[(k+i)%len(modes)]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					opens := packOpens.Load()
					at := time.Now()
					var st *packState
					var e error
					if mode == "native" {
						st, e = loadPackInventory(slices.Clone(files))
					} else {
						st, e = inv145Single(files, mode != "single", mode == "prefetch")
					}
					wall := time.Since(at)
					count := packOpens.Load() - opens
					runtime.ReadMemStats(&b)
					if e != nil {
						t.Fatal(e)
					}
					inv145Check(t, want, st, sums)
					t.Logf("rep=%d mode=%s packs=%d records=%d opens=%d wall=%s total_alloc=%d allocs=%d", i, mode, len(files), len(sums), count, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
