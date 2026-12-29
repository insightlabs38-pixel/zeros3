package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"testing"
	"time"
)

// Construct the same existing ZVN2 relative node grammar using one data
// chunk and repeated full subtrees, memoized by level and coverage.
func stageRepeatDAG3649(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
	geo := w.view.geo
	blocks := geo.blocks(w.size)
	st := VolumeCommitStats{}
	k := w.s.newVolSink(64<<10, &st)
	defer k.abort()
	chunkBytes := max(int64(64<<10), geo.block())
	data := make([]byte, int(chunkBytes))
	for i := range data {
		data[i] = pattern[i%len(pattern)]
	}
	sum := sha256.Sum256(data)
	if e := k.put(sum, data, false); e != nil {
		return st, 0, e
	}
	per := uint64(chunkBytes / geo.block())
	type key struct {
		level  int
		blocks uint64
	}
	memo := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, n uint64) (volChild, error) {
		if n == 0 || n > geo.span(level) {
			return volChild{}, fmt.Errorf("repeat coverage")
		}
		m := key{level, n}
		if x, ok := memo[m]; ok {
			return x, nil
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		if level == 0 {
			for at := uint64(0); at < n; {
				c := min(n-at, per)
				node.rows = append(node.rows, volRow{start: at, n: c, sum: sum, clen: uint32(chunkBytes), kind: volData, log: geo.blockLog})
				at += c
			}
		} else {
			span := geo.span(level - 1)
			for at := uint64(0); at < n; {
				c := min(span, n-at)
				child, e := build(level-1, c)
				if e != nil {
					return volChild{}, e
				}
				node.kids = append(node.kids, volKid{slot: int(at / span), volChild: child})
				at += c
			}
		}
		body := node.encode()
		id := sha256.Sum256(body)
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(id, body, true); e != nil {
			return volChild{}, e
		}
		x := volChild{ref: volRef{sum: id, n: uint32(len(body)), level: uint8(level)}, data: n}
		memo[m] = x
		return x, nil
	}
	level := 0
	for geo.span(level) < blocks {
		level++
	}
	root, e := build(level, blocks)
	if e != nil {
		return st, 0, e
	}
	if e = k.flush(); e != nil {
		return st, 0, e
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return st, len(memo), nil
}
func TestBacklogHomogeneousRepeat3815(t *testing.T) {
	oldProcs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldProcs)
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		ExternalFull        bool   `json:"external_full"`
		Logical             int64
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, p := range rows {
		if !p.ExternalFull {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.WireSHA {
				t.Fatal("actual source")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern); must(e) }()
			r, e := w.Commit()
			must(e)
			must(w.Close())
			rr, e := s.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			defer rr.Close()
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(rr, 0, p.Logical))
			must(e)
			if fmt.Sprintf("%x", h.Sum(nil)) != p.RawSHA {
				t.Fatal("complete public source SHA")
			}
			for _, off := range []int64{1, 4093, 65533, 1048575, p.Logical - 4097} {
				q := make([]byte, min(int64(4097), p.Logical-off))
				n, e := rr.ReadAt(q, off)
				must(e)
				if n != len(q) {
					t.Fatal("short")
				}
				for i, v := range q {
					if v != pattern[(int64(i)+off)%int64(len(pattern))] {
						t.Fatal("unaligned range")
					}
				}
			}
			measure := func(rd *VolumeReader, offsets []int64, name string) {
				buf := make([]byte, 4<<20)
				oracle := make([]byte, len(buf))
				var count, repeats int
				for _, off := range offsets {
					b0 := uint64(off >> rd.root.geo.blockLog)
					r, e := rd.view.rows(b0, rd.root.geo.blocks(off+int64(len(buf))))
					must(e)
					for j := range r {
						if r[j].kind == volData {
							count++
							if j > 0 && r[j].whole() && r[j-1].whole() && r[j].sum == r[j-1].sum && r[j].clen == r[j-1].clen {
								repeats++
							}
						}
					}
					func() {
						defer rd.s.beginRead()()
						must(rd.view.readBlocksStock3673(oracle, b0, r))
						must(rd.view.readBlocksHomogeneous3815(buf, b0, r))
					}()
					if !bytes.Equal(buf, oracle) {
						t.Fatal("exact stock candidate")
					}
				}
				run := func(stock bool) (uint64, time.Duration) {
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for _, off := range offsets {
						b0 := uint64(off >> rd.root.geo.blockLog)
						r, e := rd.view.rows(b0, rd.root.geo.blocks(off+int64(len(buf))))
						must(e)
						func() {
							defer rd.s.beginRead()()
							if stock {
								must(rd.view.readBlocksStock3673(buf, b0, r))
							} else {
								must(rd.view.readBlocksHomogeneous3815(buf, b0, r))
							}
						}()
					}
					d := time.Since(start)
					runtime.ReadMemStats(&z)
					return z.TotalAlloc - a.TotalAlloc, d
				}

				// Pair warm runs with one P and controlled GC to reduce unrelated
				// sync.Pool/GC churn, not as a production benchmark replacement.
				runtime.GC()
				oldGC := debug.SetGCPercent(-1)
				defer debug.SetGCPercent(oldGC)
				_, _ = run(true)
				_, _ = run(false)
				var oldA, newA []uint64
				var oldT, newT []time.Duration
				for i := 0; i < 9; i++ {
					var a, c uint64
					var at, ct time.Duration
					if i%2 == 0 {
						a, at = run(true)
						c, ct = run(false)
					} else {
						c, ct = run(false)
						a, at = run(true)
					}
					oldA = append(oldA, a)
					newA = append(newA, c)
					oldT = append(oldT, at)
					newT = append(newT, ct)
				}
				debug.SetGCPercent(oldGC)
				sort.Slice(oldA, func(i, j int) bool { return oldA[i] < oldA[j] })
				sort.Slice(newA, func(i, j int) bool { return newA[i] < newA[j] })
				sort.Slice(oldT, func(i, j int) bool { return oldT[i] < oldT[j] })
				sort.Slice(newT, func(i, j int) bool { return newT[i] < newT[j] })
				t.Logf("balanced %s rows=%d adjacent whole repeats=%d alloc median old=%d new=%d wall median old=%v new=%v old range=%v..%v new range=%v..%v", name, count, repeats, oldA[4], newA[4], oldT[4], newT[4], oldT[0], oldT[8], newT[0], newT[8])

				if name == "repeat" && repeats == 0 {
					t.Fatal("actual positive repeat coverage")
				}
			}
			offsets := []int64{0, 4 << 20, 8 << 20, 12 << 20, 20 << 20, 32 << 20, 40 << 20, 56 << 20}
			measure(rr, offsets, "repeat")
			// Non-vacuous exact homogeneous activation and missing whole
			// record refusal, with existing destination bytes observable.
			rows, e := rr.view.rows(0, rr.root.geo.blocks(4<<20))
			must(e)
			seed := bytes.Repeat([]byte{0xA5}, 4<<20)
			expected := bytes.Clone(seed)
			actual := bytes.Clone(seed)
			func() {
				defer rr.s.beginRead()()
				must(rr.view.readBlocksStock3673(expected, 0, rows))
				handled, e := rr.view.readHomogeneous3815(actual, 0, rows)
				must(e)
				if !handled || !bytes.Equal(actual, expected) {
					t.Fatal("homogeneous activation/exact body")
				}
				missing := append([]volRow(nil), rows...)
				absent := sha256.Sum256([]byte("deliberately absent whole repeated local component"))
				for i := range missing {
					missing[i].sum = absent
				}
				actual = bytes.Clone(seed)
				expected = bytes.Clone(seed)
				a := rr.view.readBlocksStock3673(expected, 0, missing)
				handled, e = rr.view.readHomogeneous3815(actual, 0, missing)
				if !handled || e == nil || a == nil || fmt.Sprint(e) != fmt.Sprint(a) || !bytes.Equal(actual, expected) {
					t.Fatal("whole absent exact output", handled, a, e)
				}
				actual = bytes.Clone(seed)
				handled, e = rr.view.readHomogeneous3815(actual[:len(actual)-1], 0, rows)
				if handled || e != nil || !bytes.Equal(actual, seed) {
					t.Fatal("short tail guard")
				}
			}()

			// Actual source separate ordinary and mixed controls (complete source bytes).
			data, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
			must(e)
			ow, e := s.volumeCreateWriter(int64(len(data)), VolumeGeometry{})
			must(e)
			_, e = ow.WriteAt(data, 0)
			must(e)
			root, e := ow.Commit()
			must(e)
			must(ow.Close())
			ord, e := s.VolumeOpenReader(root.Volume, root.Gen)
			must(e)
			defer ord.Close()
			measure(ord, []int64{0, 4 << 20}, "ordinary source")
			elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
			must(e)
			ew, e := s.volumeCreateWriter(int64(len(elf)), VolumeGeometry{})
			must(e)
			_, e = ew.WriteAt(elf, 0)
			must(e)
			eroot, e := ew.Commit()
			must(e)
			must(ew.Close())
			erd, e := s.VolumeOpenReader(eroot.Volume, eroot.Gen)
			must(e)
			defer erd.Close()
			measure(erd, []int64{0, 4 << 20}, "ordinary linked Go ELF")
			// Independent first-missing identity control on copied actual rows;
			// do not alter any published root or physical store record.
			missing, e := rr.view.rows(0, rr.root.geo.blocks(4<<20))
			must(e)
			missing[0].sum = sha256.Sum256([]byte("deliberately absent local test component"))
			x, y := make([]byte, 4<<20), make([]byte, 4<<20)
			func() {
				defer rr.s.beginRead()()
				a := rr.view.readBlocksStock3673(x, 0, missing)
				b := rr.view.readBlocksHomogeneous3815(y, 0, missing)
				if a == nil || fmt.Sprint(a) != fmt.Sprint(b) || !bytes.Equal(x, y) {
					t.Fatal("missing first identity error/partial output", a, b)
				}
			}()

			w2, e := s.VolumeOpenWriter(r.Volume, r.Gen)
			must(e)
			_, e = w2.WriteAt(data[:4<<20], 8<<20)
			must(e)
			next, e := w2.Commit()
			must(e)
			must(w2.Close())
			mix, e := s.VolumeOpenReader(next.Volume, next.Gen)
			must(e)
			defer mix.Close()
			measure(mix, []int64{0, 4 << 20, 8 << 20, 12 << 20}, "mixed actual source")
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal("deep", v)
			}
		})
	}
}

// Whole homogeneous requests need no multi-piece scatter plan. Only attempt
// when every row names the same complete aligned immutable record and the
// verified first stream result supplies the entire record in one response.
func (v *volView) readHomogeneous3815(p []byte, b0 uint64, rows []volRow) (bool, error) {
	if len(rows) < 4 {
		return false, nil
	}
	a, z := &rows[0], &rows[len(rows)-1]
	if a.kind != volData || z.sum != a.sum || a.start != b0 || a.off != 0 || a.clen == 0 || a.log != v.geo.blockLog || a.n == 0 || !a.whole() {
		return false, nil
	}
	n := int64(a.clen)
	if a.bytes() != int64(a.n)<<a.log || n != a.bytes() || int64(len(p))%n != 0 || int64(len(p))/n != int64(len(rows)) {
		return false, nil
	}
	at := b0
	for i := range rows {
		r := &rows[i]
		if r.start != at || r.n != a.n || r.kind != volData || r.log != a.log || r.off != 0 || r.clen != a.clen || r.sum != a.sum {
			return false, nil
		}
		if r.end() < r.start {
			return false, nil
		}
		at = r.end()
	}
	sm := &servedManifest{}
	sm.sums = append(sm.sums, a.sum[:]...)
	sm.ends = append(sm.ends, n)
	sm.man.TotalLength = n
	rd := v.s.newStreamReader(sm, byteRange{start: 0, end: n - 1})
	d, e := rd.next()
	if e != nil {
		rd.close()
		if e == io.EOF {
			e = io.ErrUnexpectedEOF
		}
		return true, e
	}
	if int64(len(d)) != n {
		rd.close()
		return false, nil
	}
	// Only the complete verified interval is reused. Never touch p before the
	// exact length is known; partial stream delivery uses the stock path.
	filled := copy(p, d)
	rd.close()
	for filled < len(p) {
		filled += copy(p[filled:], p[:filled])
	}
	return true, nil
}
func (v *volView) readBlocksHomogeneous3815(p []byte, b0 uint64, rows []volRow) error {
	if handled, e := v.readHomogeneous3815(p, b0, rows); handled {
		return e
	}
	return v.readBlocks(p, b0, rows)
}
