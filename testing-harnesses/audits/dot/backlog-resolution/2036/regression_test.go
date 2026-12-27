package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func exactNativeExtent2036(a *FileTreeFileReader, ao int64, b *FileTreeFileReader, bo, n int64) (bool, error) {
	pass := func(e ftExt) ftExt { return e }
	x, e := a.extents(ao, n, pass)
	if e != nil {
		return false, e
	}
	y, e := b.extents(bo, n, pass)
	if e != nil {
		return false, e
	}
	if len(x) != len(y) {
		return false, nil
	}
	for i, e := range x {
		f := y[i]
		if e.weave != nil || f.weave != nil || e.end-ao != f.end-bo || e.n != f.n || e.flags != f.flags || e.sum != f.sum || e.clen != f.clen || e.off != f.off || !bytes.Equal(e.data, f.data) {
			return false, nil
		}
	}
	return true, nil
}

type zdSlot2036 struct{ o, n uint64 }

func parseShardIndex2036(b []byte, size int64) ([]zdSlot2036, error) {
	if len(b) != 68 || size < 68 || crc32.Checksum(b[:64], castagnoliTable) != binary.LittleEndian.Uint32(b[64:]) {
		return nil, fmt.Errorf("shard index")
	}
	x := make([]zdSlot2036, 4)
	for i := range x {
		o, n := binary.LittleEndian.Uint64(b[i*16:]), binary.LittleEndian.Uint64(b[i*16+8:])
		if o == math.MaxUint64 && n == math.MaxUint64 {
			x[i] = zdSlot2036{o, n}
			continue
		}
		if o > uint64(size-68) || n > uint64(size-68)-o {
			return nil, fmt.Errorf("source span")
		}
		x[i] = zdSlot2036{o, n}
	}
	return x, nil
}
func TestBacklogNativeZarrPortableDelta2036(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/2011/data"
	s, e := OpenStore(t.TempDir())
	must(e)
	must(s.CreateBucket("src"))
	defer s.Close()
	trees := map[string]string{}
	heads := map[string]*FileTreeRoot{}
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit"} {
		root := filepath.Join(base, name)
		var ops []FileTreeOp
		made := map[string]bool{}
		must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			rel = filepath.ToSlash(rel)
			par := filepath.ToSlash(filepath.Dir(rel))
			if par != "." && !made[par] {
				made[par] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: par, All: true})
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			key := name + "/" + rel
			_, e = s.PutObject("src", key, b, "", nil)
			if e != nil {
				return e
			}
			from := ComposeSource{Bucket: "src", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: rel, All: true, From: &from, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
			return nil
		}))
		id := newUUIDv7()
		r, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		must(e)
		trees[name] = id
		heads[name] = r.Root
	}
	oldTree, newTree := trees["t5-zstd-base"], trees["t5-zstd-edit"]
	old, e := s.FileTreeOpenReader(oldTree, 1)
	must(e)
	defer old.Close()
	neu, e := s.FileTreeOpenReader(newTree, 1)
	must(e)
	defer neu.Close()
	metaA, e := old.Open("zarr.json")
	must(e)
	metaB, e := neu.Open("zarr.json")
	must(e)
	same, e := exactNativeExtent2036(metaA, 0, metaB, 0, metaA.Info.Size)
	must(e)
	if !same || metaA.Info.Size != metaB.Info.Size {
		t.Fatal("identical source metadata required")
	}
	var keys []string
	must(neu.Walk("c", func(i FileTreeInfo) error {
		if i.Type.IsRegular() {
			keys = append(keys, "c/"+i.Path)
		}
		return nil
	}))
	sort.Strings(keys)
	var ops []FileTreeOp
	var unchanged, extentHits, bodyCompare int
	var oldRead, newRead, literal, oldRefs, fullWire int64
	for _, key := range keys {
		a, e := old.Open(key)
		must(e)
		b, e := neu.Open(key)
		must(e)
		if a.Info.Size == b.Info.Size {
			q, e := exactNativeExtent2036(a, 0, b, 0, a.Info.Size)
			must(e)
			if q {
				unchanged++
				continue
			}
		}
		// Actual target bytes are read once for portable literal and whole SHA.
		target := make([]byte, b.Info.Size)
		must(repReadFullAt(b, target, 0))
		newRead += int64(len(target))
		oldIdx := make([]byte, 68)
		must(repReadFullAt(a, oldIdx, a.Info.Size-68))
		oldRead += 68
		oi, e := parseShardIndex2036(oldIdx, a.Info.Size)
		must(e)
		ni, e := parseShardIndex2036(target[len(target)-68:], b.Info.Size)
		must(e)
		sha := fmt.Sprintf("%x", sha256.Sum256(target))
		type piece struct {
			o, n int64
			r    RootRange
		}
		var ps []piece
		var lr, rr int64
		for i, v := range ni {
			if v.o == math.MaxUint64 {
				continue
			}
			off, n := int64(v.o), int64(v.n)
			src := oi[i]
			reuse := false
			if src.o != math.MaxUint64 && src.n == v.n {
				q, e := exactNativeExtent2036(a, int64(src.o), b, off, n)
				must(e)
				if q {
					extentHits++
					reuse = true
				} else {
					bodyCompare++
					v := make([]byte, n)
					must(repReadFullAt(a, v, int64(src.o)))
					oldRead += n
					reuse = bytes.Equal(v, target[off:off+n])
				}
			}
			if reuse {
				x := ComposeSource{Tree: oldTree, Generation: 1, Commitment: fmt.Sprintf("%x", heads["t5-zstd-base"].commit), Path: key}
				nn := n
				ps = append(ps, piece{off, n, RootRange{From: &x, Offset: int64(src.o), Length: &nn}})
				rr += n
			} else {
				ps = append(ps, piece{off, n, RootRange{Data: target[off : off+n]}})
				lr += n
			}
		}
		sort.Slice(ps, func(i, j int) bool { return ps[i].o < ps[j].o })
		var ranges []RootRange
		var at int64
		for _, p := range ps {
			if p.o < at {
				t.Fatal("unexpected overlapping actual producer span")
			}
			if p.o > at {
				ranges = append(ranges, RootRange{Data: target[at:p.o]})
				lr += p.o - at
			}
			ranges = append(ranges, p.r)
			at = p.o + p.n
		}
		if at < int64(len(target)) {
			ranges = append(ranges, RootRange{Data: target[at:]})
			lr += int64(len(target)) - at
		}
		delta := FileTreeOp{Op: "compose", Path: key, All: true, SHA256: sha, Ranges: ranges}
		full := FileTreeOp{Op: "compose", Path: key, All: true, SHA256: sha, Ranges: []RootRange{{Data: target}}}
		dp, e := json.Marshal(delta)
		must(e)
		fp, e := json.Marshal(full)
		must(e)
		fullWire += int64(len(fp) + 1)
		if len(dp) < len(fp) {
			ops = append(ops, delta)
			literal += lr
			oldRefs += rr
		} else {
			ops = append(ops, full)
			literal += int64(len(target))
		}
	}
	var wire bytes.Buffer
	for _, o := range ops {
		must(json.NewEncoder(&wire).Encode(o))
	}
	var decoded []FileTreeOp
	dec := json.NewDecoder(bytes.NewReader(wire.Bytes()))
	for {
		var o FileTreeOp
		e := dec.Decode(&o)
		if e == io.EOF {
			break
		}
		must(e)
		decoded = append(decoded, o)
	}
	if unchanged != 29 || len(decoded) != 3 || literal != 61019 || oldRefs != 273643 || int64(wire.Len()) >= fullWire {
		t.Fatal("actual planner economics", unchanged, len(decoded), literal, oldRefs, wire.Len(), fullWire)
	}
	a, e := s.FileTreeApply(oldTree, FileTreeApplyOptions{Expect: 1, Commitment: heads["t5-zstd-base"].commit}, func(fn func(int, *FileTreeOp) error) error {
		for i := range decoded {
			if e := fn(i+1, &decoded[i]); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	if a.Root == nil || a.Root.Gen != 2 {
		t.Fatal("atomic publication")
	}
	out := "/tmp/zs-resume/studies/2036/out/extracted"
	must(os.MkdirAll(out, 0700))
	for _, g := range []uint64{1, 2} {
		r, e := s.FileTreeOpenReader(oldTree, g)
		must(e)
		_, e = r.Export("", filepath.Join(out, fmt.Sprint(g)), false)
		must(e)
		r.Close()
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual unchanged=%d edited=%d exact-extent-hits=%d body-compare=%d old-read=%d new-read=%d literal=%d old-refs=%d actual-json=%d whole-json=%d", unchanged, len(ops), extentHits, bodyCompare, oldRead, newRead, literal, oldRefs, wire.Len(), fullWire)
}
