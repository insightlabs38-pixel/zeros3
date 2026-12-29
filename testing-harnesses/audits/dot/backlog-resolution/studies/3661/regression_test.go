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
	"testing"
	"time"
)

func stageRepeatDAG3661(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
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
func TestBacklogNativeWholeClone3661(t *testing.T) {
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
		Blocks              uint64
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 3 {
		t.Fatal(e)
	}
	for _, p := range rows {
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			wire, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
				t.Fatal("actual source wire")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			defer w.Close()
			func() { defer s.beginOp()(); _, _, e := stageRepeatDAG3661(w, pattern); must(e) }()
			var src *VolumeReader
			var root *VolumeRoot
			if p.ExternalFull {
				root, e = w.Commit()
				must(e)
				must(w.Close())
				src, e = s.VolumeOpenReader(root.Volume, root.Gen)
				must(e)
				defer src.Close()
			} else {
				root = &VolumeRoot{Volume: w.vol, Gen: 1, Size: p.Logical, geo: w.view.geo, tree: w.view.tree.ref, Data: p.Blocks, Created: time.Now().UTC()}
				root.seal()
				src = &VolumeReader{s: s, root: root, view: w.view}
			}
			clone := func(stock bool) (*VolumeWriter, *VolumeRoot, time.Duration, uint64) {
				d, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
				must(e)
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				parts := []VolumeClone{{From: 0, Off: 0, Len: p.Logical}}
				if stock {
					must(d.stockClone3661(src, parts))
				} else {
					must(d.Clone(src, parts))
				}
				elapsed := time.Since(st)
				runtime.ReadMemStats(&z)
				if !stock {
					if !d.folded || d.view.tree.ref != root.tree || len(d.pend) != 0 || len(d.dirty) != 0 || len(d.capRefs) != 1 || d.capRefs[0] != root.tree {
						t.Fatal("whole physical root directly adopted")
					}
					cap := s.captureVolumes(nil)
					found := false
					for _, x := range cap.roots {
						if x.key == d.vol+"/uncommitted" && len(x.refs) == 1 && x.refs[0] == root.tree {
							found = true
						}
					}
					if !found {
						t.Fatal("uncaptured direct root")
					}
				}
				if !p.ExternalFull {
					return d, nil, elapsed, z.TotalAlloc - a.TotalAlloc
				}
				out, e := d.Commit()
				must(e)
				return d, out, elapsed, z.TotalAlloc - a.TotalAlloc
			}
			d, dr, elapsed, alloc := clone(false)
			defer d.Close()
			verify := func(read func([]byte, int64) (int, error)) {
				for _, off := range []int64{0, 1, 4093, p.Logical / 3, p.Logical / 2, p.Logical - 4097, p.Logical - 127} {
					n := min(int64(4097), p.Logical-off)
					buf := make([]byte, n)
					m, e := read(buf, off)
					if e != nil && e != io.EOF {
						t.Fatal(e)
					}
					if m != len(buf) {
						t.Fatal("short selected")
					}
					for i, v := range buf {
						if v != pattern[(off+int64(i))%int64(len(pattern))] {
							t.Fatal("actual selected fill", off, i)
						}
					}
				}
			}
			if !p.ExternalFull {
				verify(d.ReadAt)
				must(d.Close())
				for _, r := range s.captureVolumes(nil).roots {
					if r.key == d.vol+"/uncommitted" {
						t.Fatal("aborted clone still captured")
					}
				}
				t.Logf("actual virtual4TiB private native whole clone identical map ref and selected bytes, wall=%s allocated=%d; no giant publish", elapsed, alloc)
				return
			}
			must(d.Close())
			stock, sr, stockElapsed, stockAlloc := clone(true)
			must(stock.Close())
			t.Logf("actual native whole clone logical=%d root ref unchanged=%v candidate=%s/%d old=%s/%d", p.Logical, dr.tree == root.tree, elapsed, alloc, stockElapsed, stockAlloc)
			if dr.tree != root.tree || dr.Volume == root.Volume || dr.OriginVol != "" {
				t.Fatal("ordinary Clone identity semantics")
			}
			must(src.Close())
			must(s.VolumeDelete(root.Volume))
			for _, out := range []*VolumeRoot{dr, sr} {
				r, e := s.VolumeOpenReader(out.Volume, out.Gen)
				must(e)
				verify(r.ReadAt)
				h := sha256.New()
				_, e = io.Copy(h, io.NewSectionReader(r, 0, p.Logical))
				must(e)
				if fmt.Sprintf("%x", h.Sum(nil)) != p.RawSHA {
					t.Fatal("source-retired whole byte proof")
				}
				must(r.Close())
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal("native whole clone deep")
			}
		})
	}
}
func TestBacklogNativeWholeCloneFallback3661(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	size := int64(1 << 20)
	w, e := s.volumeCreateWriter(size, VolumeGeometry{})
	must(e)
	defer w.Close()
	_, e = w.WriteAt(bytes.Repeat([]byte{7}, 4096), 8192)
	must(e)
	must(w.WriteZeroes(16384, 4096))
	r, e := w.Commit()
	must(e)
	must(w.Close())
	src, e := s.VolumeOpenReader(r.Volume, r.Gen)
	must(e)
	defer src.Close()
	if len(src.root.runs) == 0 {
		t.Fatal("ordinary overlay source control missing")
	}
	var outputs []*VolumeRoot
	for _, stock := range []bool{false, true} {
		d, e := s.volumeCreateWriter(size, VolumeGeometry{})
		must(e)
		_, e = d.WriteAt(bytes.Repeat([]byte{9}, 4096), 0)
		must(e)
		if d.tryWholeClone(src, []VolumeClone{{0, 0, size}}) {
			t.Fatal("pristine/overlay guard missed")
		}
		if stock {
			must(d.stockClone3661(src, []VolumeClone{{0, 0, size}}))
		} else {
			must(d.Clone(src, []VolumeClone{{0, 0, size}}))
		}
		out, e := d.Commit()
		must(e)
		must(d.Close())
		outputs = append(outputs, out)
	}
	want := make([]byte, size)
	_, e = src.ReadAt(want, 0)
	must(e)
	for _, out := range outputs {
		rr, e := s.VolumeOpenReader(out.Volume, out.Gen)
		must(e)
		got := make([]byte, size)
		_, e = rr.ReadAt(got, 0)
		must(e)
		if !bytes.Equal(got, want) {
			t.Fatal("ordinary overlay/dirty clone fallback")
		}
		must(rr.Close())
	}
}
