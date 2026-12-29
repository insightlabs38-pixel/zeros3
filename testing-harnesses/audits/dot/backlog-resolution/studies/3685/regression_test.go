package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"
)

type testSparseSpan3660 struct {
	start, end, physical int64
	fill                 [4]byte
	kind                 uint16
}
type sparseInterior3660 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3660(spans []testSparseSpan3660) []testSparseSpan3660 {
	out := make([]testSparseSpan3660, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3660(w *VolumeWriter, spans []testSparseSpan3660) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3660
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3660{uint64(lo), uint64(hi), x.fill})
			mapped += (hi - lo) * bs
		}
	}
	if len(interior) == 0 {
		return
	}
	k := w.s.newVolSink(256<<10, &st)
	defer k.abort()
	patterns := map[[4]byte][32]byte{}
	chunkLen := max(int64(64<<10), bs)
	for _, x := range interior {
		if _, ok := patterns[x.pattern]; !ok {
			body := bytes.Repeat(x.pattern[:], int(chunkLen/4))
			sum := sha256.Sum256(body)
			if err = k.put(sum, body, false); err != nil {
				return
			}
			patterns[x.pattern] = sum
		}
	}
	per := uint64(chunkLen / bs)
	type key struct {
		level   int
		pattern [4]byte
	}
	full := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, base uint64) (volChild, error) {
		calls++
		span := geo.span(level)
		end := base + span
		first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
		if first == len(interior) || interior[first].lo >= end {
			return volChild{}, nil
		}
		f := interior[first]
		covered := f.lo <= base && f.hi >= end
		fk := key{level, f.pattern}
		if covered {
			if v, ok := full[fk]; ok {
				return v, nil
			}
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		var n uint64
		if node.leaf {
			for _, x := range interior[first:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(base, x.lo), min(end, x.hi)
				for pos := lo; pos < hi; {
					take := min(per, hi-pos)
					node.rows = volAppendRow(node.rows, volRow{start: pos - base, n: take, sum: patterns[x.pattern], clen: uint32(chunkLen), kind: volData, log: geo.blockLog})
					n += take
					pos += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				x, e := build(level-1, base+uint64(slot)*cs)
				if e != nil {
					return volChild{}, e
				}
				if x.ref.n > 0 {
					node.kids = append(node.kids, volKid{slot: slot, volChild: x})
					n += x.data
				}
			}
		}
		if n == 0 {
			return volChild{}, nil
		}
		body := node.encode()
		ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(ref.sum, body, true); e != nil {
			return volChild{}, e
		}
		result := volChild{ref: ref, data: n}
		if covered {
			if n != span {
				return volChild{}, errRepMismatch
			}
			full[fk] = result
		}
		return result, nil
	}
	level := 0
	for geo.span(level) < geo.blocks(w.size) {
		level++
	}
	root, e := build(level, 0)
	if e != nil {
		err = e
		return
	}
	if root.data*uint64(bs) != uint64(mapped) {
		err = errRepMismatch
		return
	}
	if err = k.flush(); err != nil {
		return
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return
}
func actualSpans3660(t *testing.T, wire []byte, size int64) []testSparseSpan3660 {
	t.Helper()
	if len(wire) < 28 || binary.LittleEndian.Uint32(wire) != 0xed26ff3a {
		t.Fatal("actual source sparse header")
	}
	block := int64(binary.LittleEndian.Uint32(wire[12:]))
	count := int(binary.LittleEndian.Uint32(wire[20:]))
	at := int(binary.LittleEndian.Uint16(wire[8:]))
	ch := int(binary.LittleEndian.Uint16(wire[10:]))
	var spans []testSparseSpan3660
	pos := int64(0)
	for i := 0; i < count; i++ {
		if at+ch > len(wire) {
			t.Fatal("header boundary")
		}
		kind := binary.LittleEndian.Uint16(wire[at:])
		n := int64(binary.LittleEndian.Uint32(wire[at+4:])) * block
		total := int(binary.LittleEndian.Uint32(wire[at+8:]))
		if total < ch || at+total > len(wire) || n <= 0 || n > size-pos {
			t.Fatal("wire span")
		}
		v := testSparseSpan3660{start: pos, end: pos + n, kind: kind, physical: int64(at + ch)}
		switch kind {
		case 0xcac1:
			if int64(total-ch) != n {
				t.Fatal("raw source range")
			}
		case 0xcac2:
			if total != ch+4 {
				t.Fatal("fill source range")
			}
			copy(v.fill[:], wire[at+ch:at+ch+4])
		case 0xcac3:
			if total != ch {
				t.Fatal("hole source range")
			}
		default:
			t.Fatal("unexpected source chunk")
		}
		spans = append(spans, v)
		pos += n
		at += total
	}
	if pos != size || at != len(wire) {
		t.Fatal("source complete")
	}
	return coalesceAndroidFill3660(spans)
}

type pairSource3660 struct {
	Name, Path   string
	WireSHA      string `json:"wire_sha"`
	Logical      int64
	ExternalFull bool `json:"external_full"`
}

func TestBacklogNativeRepeatedDeltaClosure3685(t *testing.T) {
	load := func(path string) []pairSource3660 {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		var xs []pairSource3660
		if e = json.Unmarshal(b, &xs); e != nil || len(xs) != 2 {
			t.Fatal(e)
		}
		return xs
	}
	as, bs := load("/tmp/zs-resume/studies/3654/out/producer.json"), load("/tmp/zs-resume/studies/3659/out/producer.json")
	for i, a := range as {
		b := bs[i]
		for _, block := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", a.Name, block), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				source := func(p pairSource3660) []testSparseSpan3660 {
					wire, e := os.ReadFile(p.Path)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA || p.Logical != a.Logical {
						t.Fatal("source identity")
					}
					return actualSpans3660(t, wire, p.Logical)
				}
				af, bf := source(a), source(b)
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				aw, e := s.volumeCreateWriter(a.Logical, VolumeGeometry{Block: block})
				must(e)
				defer aw.Close()
				func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3660(aw, af); must(e) }()
				var old, newr *VolumeRoot
				if a.ExternalFull {
					old, e = aw.Commit()
					must(e)
					must(aw.Close())
				} else {
					old = &VolumeRoot{Volume: aw.vol, Gen: 1, Size: a.Logical, Created: time.Now().UTC(), geo: aw.view.geo, tree: aw.view.tree.ref, Data: aw.view.tree.data, Zero: aw.view.tree.zero}
					old.seal()
				}
				var bw *VolumeWriter
				if a.ExternalFull {
					bw, e = s.VolumeOpenWriter(old.Volume, old.Gen)
				} else {
					bw, e = s.volumeCreateWriter(a.Logical, VolumeGeometry{Block: block})
				}
				must(e)
				defer bw.Close()
				func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3660(bw, bf); must(e) }()
				if a.ExternalFull {
					newr, e = bw.Commit()
					must(e)
					must(bw.Close())
				} else {
					newr = &VolumeRoot{Volume: bw.vol, Gen: 1, Size: b.Logical, Created: time.Now().UTC(), geo: bw.view.geo, tree: bw.view.tree.ref, Data: bw.view.tree.data, Zero: bw.view.tree.zero}
					newr.seal()
				}
				raw, ok := s.volDeltaRepeatedNeeds(newr, old)
				if !ok {
					t.Fatal("actual known pair not selected")
				}
				want, e := planBundleChunks(raw)
				must(e)
				now := time.Now()
				got, e := s.volNeeds(newr, old)
				must(e)
				if !reflect.DeepEqual(want, got) {
					t.Fatal("native sorted closure", len(want), len(got))
				}
				expected := map[int]int{4096: 14, 65536: 9}
				if a.ExternalFull {
					expected = map[int]int{4096: 8, 65536: 5}
					seq, e := s.volNeedsOfMode(newr, old, map[[32]byte]bool{}, false)
					must(e)
					legacy, e := planBundleChunks(seq)
					must(e)
					if !reflect.DeepEqual(legacy, got) {
						t.Fatal("exact old occurrence oracle", legacy, got)
					}
				}
				if len(got) != expected[block] {
					t.Fatal("actual descriptor count", got, expected[block])
				}
				t.Logf("actual source logical=%d block=%d unique changed closure=%d wall=%v", a.Logical, block, len(got), time.Since(now))
				if !a.ExternalFull {
					return
				}
				var full, delta bytes.Buffer
				_, e = s.VolumeBundleExport(old.Volume, old.Gen, 0, &full)
				must(e)
				_, e = s.VolumeBundleExport(newr.Volume, newr.Gen, old.Gen, &delta)
				must(e)
				dst, e := OpenStore(t.TempDir())
				must(e)
				defer dst.Close()
				_, e = dst.VolumeBundleImport(bytes.NewReader(full.Bytes()), false)
				must(e)
				r, e := dst.VolumeBundleImport(bytes.NewReader(delta.Bytes()), false)
				must(e)
				if r.Root.commit != newr.commit {
					t.Fatal("recipient root commitment")
				}
				hash := func(s *Store, root *VolumeRoot) [32]byte {
					r, e := s.VolumeOpenReader(root.Volume, root.Gen)
					must(e)
					defer r.Close()
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(r, 0, root.Size))
					must(e)
					if n != root.Size {
						t.Fatal("full exact size")
					}
					var out [32]byte
					copy(out[:], h.Sum(nil))
					return out
				}
				if hash(s, newr) != hash(dst, r.Root) {
					t.Fatal("recipient complete staged native aligned fill SHA")
				}
				v, e := dst.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v)
				}
				t.Logf("actual native same-ID delta bytes=%d full base=%d, recipient exact staged aligned-fill source SHA", delta.Len(), full.Len())
				// ordinary overlay fallback, exact occurrence result.
				ed, e := s.VolumeOpenWriter(newr.Volume, newr.Gen)
				must(e)
				_, e = ed.WriteAt(bytes.Repeat([]byte{0x5c}, block), 0)
				must(e)
				changed, e := ed.Commit()
				must(e)
				must(ed.Close())
				if _, ok = s.volDeltaRepeatedNeeds(changed, newr); ok {
					t.Fatal("overlay route not rejected")
				}
				got, e = s.volNeeds(changed, newr)
				must(e)
				seq, e := s.volNeedsOfMode(changed, newr, map[[32]byte]bool{}, false)
				must(e)
				want, e = planBundleChunks(seq)
				must(e)
				if !reflect.DeepEqual(got, want) {
					t.Fatal("overlay fallback")
				}
			})
		}
	}
}
func TestBacklogNativeDeltaPairControls3685(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	stage := func(size int64, spans []testSparseSpan3660) *VolumeRoot {
		w, e := s.volumeCreateWriter(size, VolumeGeometry{})
		must(e)
		defer w.Close()
		func() {
			defer s.beginOp()()
			_, _, _, e = stageSparseInteriors3660(w, coalesceAndroidFill3660(spans))
			must(e)
		}()
		r, e := w.Commit()
		must(e)
		return r
	}
	const half = int64(16 << 20)
	// Same target physical subtree at two locations: only one location agrees
	// with base. A target-only memo or global set difference would be wrong.
	p, q := [4]byte{1, 2, 3, 4}, [4]byte{5, 6, 7, 8}
	base := stage(2*half, []testSparseSpan3660{{start: 0, end: half, kind: 0xcac2, fill: p}, {start: half, end: 2 * half, kind: 0xcac2, fill: q}})
	target := stage(2*half, []testSparseSpan3660{{start: 0, end: 2 * half, kind: 0xcac2, fill: p}})
	got, ok := s.volDeltaRepeatedNeeds(target, base)
	if !ok {
		t.Fatal("controlled repeated target pair absent")
	}
	a, e := planBundleChunks(got)
	must(e)
	legacy, e := s.volNeedsOfMode(target, base, map[[32]byte]bool{}, false)
	must(e)
	b, e := planBundleChunks(legacy)
	must(e)
	if !reflect.DeepEqual(a, b) || len(a) == 0 {
		t.Fatal("position-aware exact closure", a, b)
	}
	repeatedData := sha256.Sum256(bytes.Repeat(p[:], 65536/4))
	found := false
	for _, x := range a {
		if x.sha == repeatedData {
			found = true
		}
	}
	if !found {
		t.Fatal("changed location must retain globally shared data identity")
	}
	smaller := stage(65536, []testSparseSpan3660{{start: 0, end: 65536, kind: 0xcac2, fill: p}})
	if _, ok := s.volDeltaRepeatedNeeds(target, smaller); ok {
		t.Fatal("lower root admitted")
	}
	a, e = s.volNeeds(target, smaller)
	must(e)
	legacy, e = s.volNeedsOfMode(target, smaller, map[[32]byte]bool{}, false)
	must(e)
	b, e = planBundleChunks(legacy)
	must(e)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("lower root fallback")
	}
	broken := *target
	broken.tree.sum = sha256.Sum256([]byte("missing local synthetic map identity"))
	if _, ok := s.volDeltaRepeatedNeeds(&broken, base); ok {
		t.Fatal("missing node accepted")
	}
	_, e = s.volNeeds(&broken, base)
	_, f := s.volNeedsOfMode(&broken, base, map[[32]byte]bool{}, false)
	if e == nil || fmt.Sprint(e) != fmt.Sprint(f) {
		t.Fatal("missing node fallback", e, f)
	}
}
