package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// Construct the same existing ZVN2 relative node grammar using one data
// chunk and repeated full subtrees, memoized by level and coverage.
func stageRepeatDAG3653(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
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
func TestBacklogNativeRepeatFillDAG3653(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, WireSHA, RawSHA, Pattern string
		Logical                              int64
		Blocks                               uint64
		ExternalFull                         bool
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	} // snake_case fields explicitly decoded below
	var actual []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		ExternalFull        bool   `json:"external_full"`
		Logical             int64
		Blocks              uint64
	}
	if e = json.Unmarshal(b, &actual); e != nil || len(actual) != 3 {
		t.Fatal(e, len(actual))
	}
	for _, p := range actual {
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
				t.Fatal("actual pinned external sparse image")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			defer w.Close()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var st VolumeCommitStats
			var distinct int
			func() { defer s.beginOp()(); st, distinct, e = stageRepeatDAG3653(w, pattern); must(e) }()
			elapsed := time.Since(start)
			runtime.ReadMemStats(&z)
			t.Logf("repeat native staged logical=%d blocks=%d distinct map nodes=%d written map bytes=%d data bytes=%d elapsed=%s alloc=%d", p.Logical, p.Blocks, distinct, st.NodeBytes, st.BlockBytes, elapsed, z.TotalAlloc-a.TotalAlloc)
			if distinct > 30 || st.BlocksNew != 1 || w.view.tree.data != p.Blocks {
				t.Fatal("repeat DAG physical geometry")
			}
			verify := func(read func([]byte, int64) error, size int64) {
				for _, off := range []int64{0, 1, 4093, size / 3, size / 2, size - 4097, size - 127} {
					n := min(int64(4097), size-off)
					q := make([]byte, n)
					must(read(q, off))
					for i, v := range q {
						if v != pattern[(off+int64(i))%int64(len(pattern))] {
							t.Fatal("sample exact fill", off, i)
						}
					}
				}
			}
			verify(func(q []byte, off int64) error { return w.view.readAt(q, off, nil) }, p.Logical)
			if !p.ExternalFull {
				nodes := 0
				var blocks int
				s.volWalk(&volWalker{}, []volRootRefs{{key: "uncommitted-repeat", geo: w.view.geo, refs: []volRef{w.view.tree.ref}}}, func(n *volWalkNode, v volParsed, e error) { must(e); nodes++; blocks += len(v.blocks) })
				if nodes != distinct {
					t.Fatal("distinct native graph walk", nodes, distinct)
				}
				t.Logf("virtual selected proof only; native unique map walk nodes=%d block-reference slots=%d; do not publish giant or run occurrence export", nodes, blocks)
				root := &VolumeRoot{Volume: w.vol, Gen: 1, Size: p.Logical, geo: w.view.geo, tree: w.view.tree.ref, Data: p.Blocks}
				private := &VolumeReader{s: s, root: root, view: w.view}
				var got []VolumeExtent
				st := time.Now()
				must(private.Extents(func(x VolumeExtent) error { got = append(got, x); return nil }))
				if !reflect.DeepEqual(got, []VolumeExtent{{Off: 0, Len: p.Logical}}) {
					t.Fatal("giant private uniform extent", got)
				}
				t.Logf("4TiB native verified uniform extent time=%s", time.Since(st))
				return
			}
			r, e := w.Commit()
			must(e)
			must(w.Close())
			rr, e := s.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			compareExtents3653(t, rr)
			hash := sha256.New()
			_, e = io.Copy(hash, io.NewSectionReader(rr, 0, p.Logical))
			must(e)
			if fmt.Sprintf("%x", hash.Sum(nil)) != p.RawSHA {
				t.Fatal("actual full external expanded SHA")
			}
			verify(func(q []byte, off int64) error { _, e := rr.ReadAt(q, off); return e }, p.Logical)
			must(rr.Close())
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal("native deep", v)
			}
			nodes := map[[32]byte]bool{}
			seq, e := s.volNeedsOf(r, nil, nodes)
			must(e)
			unique, e := s.volNeeds(r, nil)
			must(e)
			t.Logf("existing full export closure occurrence descriptors=%d unique=%d nodes=%d", len(seq), len(unique), len(nodes))
			var wireOut bytes.Buffer
			_, e = s.VolumeBundleExport(r.Volume, r.Gen, 0, &wireOut)
			must(e)
			dst, e := OpenStore(t.TempDir())
			must(e)
			defer dst.Close()
			received, e := dst.VolumeBundleImport(bytes.NewReader(wireOut.Bytes()), true)
			must(e)
			recv, e := dst.VolumeOpenReader(received.Root.Volume, received.Root.Gen)
			must(e)
			verify(func(q []byte, off int64) error { _, e := recv.ReadAt(q, off); return e }, p.Logical)
			hash.Reset()
			_, e = io.Copy(hash, io.NewSectionReader(recv, 0, p.Logical))
			must(e)
			if fmt.Sprintf("%x", hash.Sum(nil)) != p.RawSHA {
				t.Fatal("recipient full proof")
			}
			must(recv.Close())
			t.Logf("actual exact native bundle bytes=%d", wireOut.Len())
			w2, e := s.VolumeOpenWriter(r.Volume, r.Gen)
			must(e)
			patch := bytes.Repeat([]byte{0xa7}, 4096)
			off := int64(4096 * 17)
			_, e = w2.WriteAt(patch, off)
			must(e)
			next, e := w2.Commit()
			must(e)
			must(w2.Close())
			oldr, e := s.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			verify(func(q []byte, off int64) error { _, e := oldr.ReadAt(q, off); return e }, p.Logical)
			must(oldr.Close())
			newr, e := s.VolumeOpenReader(next.Volume, next.Gen)
			must(e)
			compareExtents3653(t, newr)
			got := make([]byte, len(patch))
			_, e = newr.ReadAt(got, off)
			must(e)
			if !bytes.Equal(got, patch) {
				t.Fatal("repeat DAG copy-on-write edit")
			}
			_, e = newr.ReadAt(got, off+4096)
			must(e)
			for i, v := range got {
				if v != pattern[i%len(pattern)] {
					t.Fatal("untouched repeated neighbor")
				}
			}
			must(newr.Close())
			v, e = s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal("native after COW deep")
			}
			t.Log("ordinary COW generation preserved older repeated DAG and exact changed neighbor")

		})
	}
}

func compareExtents3653(t *testing.T, r *VolumeReader) {
	t.Helper()
	var a, b []VolumeExtent
	st := time.Now()
	e := r.stockExtents3653(func(x VolumeExtent) error { a = append(a, x); return nil })
	oldWall := time.Since(st)
	st = time.Now()
	g := r.Extents(func(x VolumeExtent) error { b = append(b, x); return nil })
	newWall := time.Since(st)
	if fmt.Sprint(e) != fmt.Sprint(g) || !reflect.DeepEqual(a, b) {
		t.Fatal("exact native allocation extents", a, b, e, g)
	}
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual native allocation extents=%d ordinary=%s new=%s", len(a), oldWall, newWall)
	if len(a) > 0 {
		err := fmt.Errorf("consumer stop")
		if e = r.Extents(func(VolumeExtent) error { return err }); e != err {
			t.Fatal("callback error ownership", e)
		}
	}
}
func TestBacklogNativeMixedVolumeExtents3653(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.volumeCreateWriter(1<<20, VolumeGeometry{})
	must(e)
	defer w.Close()
	_, e = w.WriteAt(bytes.Repeat([]byte{3}, 4096), 0)
	must(e)
	must(w.WriteZeroes(4096, 8192))
	_, e = w.WriteAt(bytes.Repeat([]byte{7}, 8192), 64<<10)
	must(e)
	r, e := w.Commit()
	must(e)
	must(w.Close())
	a, e := s.VolumeOpenReader(r.Volume, r.Gen)
	must(e)
	compareExtents3653(t, a)
	must(a.Close())
	w, e = s.VolumeOpenWriter(r.Volume, r.Gen)
	must(e)
	must(w.Discard(4096, 4096))
	must(w.WriteZeroes(128<<10, 4096))
	r, e = w.Commit()
	must(e)
	must(w.Close())
	a, e = s.VolumeOpenReader(r.Volume, r.Gen)
	must(e)
	compareExtents3653(t, a)
	must(a.Close())
	z, e := s.volumeCreateWriter((1<<20)+5, VolumeGeometry{})
	must(e)
	defer z.Close()
	must(z.WriteZeroes(0, 1<<20))
	_, e = z.WriteAt([]byte{0, 0, 0, 0, 0}, 1<<20)
	must(e)
	zr, e := z.Commit()
	must(e)
	must(z.Close())
	a, e = s.VolumeOpenReader(zr.Volume, zr.Gen)
	must(e)
	compareExtents3653(t, a)
	must(a.Close())
}
