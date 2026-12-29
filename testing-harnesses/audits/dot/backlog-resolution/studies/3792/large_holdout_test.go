package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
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

func TestBacklogNativeRepeatArchiveMixed3735(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	must(e)
	var inputs []pairSource3660
	must(json.Unmarshal(b, &inputs))
	for _, p := range inputs {
		if !p.ExternalFull {
			continue
		}
		wire, e := os.ReadFile(p.Path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
			t.Fatal("actual source wire")
		}
		spans := actualSpans3660(t, wire, p.Logical)
		s, e := OpenStore(t.TempDir())
		must(e)
		defer s.Close()
		w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
		must(e)
		func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3660(w, spans); must(e) }()
		root, e := w.Commit()
		must(e)
		must(w.Close())
		r, e := s.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, io.NewSectionReader(r, 0, r.Size()))
		must(e)
		must(r.Close())
		digest := h.Sum(nil)
		dir := t.TempDir()
		rs := []archiveRoot{{Kind: "volume", ID: root.Volume, Generation: root.Gen}}
		var old, new bytes.Buffer
		_, e = writeArchive(s, nil, rs, &old, archiveOptions{codec: archRaw, workers: 1, legacyVolumeMap: true})
		must(e)
		_, e = writeArchive(s, nil, rs, &new, archiveOptions{codec: archRaw, workers: 1})
		must(e)
		lp, np := filepath.Join(dir, "legacy.zsa"), filepath.Join(dir, "repeat.zsa")
		must(os.WriteFile(lp, old.Bytes(), 0600))
		must(os.WriteFile(np, new.Bytes(), 0600))
		_, orecs, oc := repeatArchiveInspect3735(t, lp)
		hdr, nrecs, nc := repeatArchiveInspect3735(t, np)
		if hdr.Roots[0].PortableMap != archiveVolumeRepeatMap || !bytes.Equal(orecs, nrecs) || nc >= oc || new.Len() >= old.Len() {
			t.Fatal("mixed native archive economics", oc, nc, old.Len(), new.Len())
		}
		for _, path := range []string{lp, np} {
			v, e := verifyArchives([]string{path})
			must(e)
			if len(v) != 1 || v[0].Status != "verified" {
				t.Fatal("mixed archive verification")
			}
			if !bytes.Equal(repeatArchiveNativeSHA3735(t, path, root.Volume, root.Gen, p.Logical), digest) {
				t.Fatal("mixed native whole SHA")
			}
			script := repeatArchivePython3735(t, path, dir, "portable.py")
			if !bytes.Equal(repeatArchivePortableSHA3735(t, script, path, root.Volume, dir), digest) {
				t.Fatal("mixed portable whole SHA")
			}
		}
		must(s.VolumeDelete(root.Volume))
		t.Logf("actual mixed filled-interior native root legacy=%d compact=%d catalog=%d->%d exact digest", old.Len(), new.Len(), oc, nc)
	}
}
