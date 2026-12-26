package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestBacklogNativeZarrFacts1952(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("source"))
	type fileRow struct {
		Path, SHA256 string
		Bytes        int
	}
	type arrayRow struct {
		Name  string
		Files []fileRow
	}
	loadManifest := func(p string) []arrayRow {
		raw, e := os.ReadFile(p)
		ok(e)
		var a []arrayRow
		ok(json.Unmarshal(raw, &a))
		return a
	}
	arrays := loadManifest("/tmp/zs-resume/studies/1937/manifest.json")
	extra := loadManifest("/tmp/zs-resume/studies/1952/controls/manifest.json")
	type expectedRow struct {
		Group, Endian, SHA256, Acc            string
		Index, Offset, Bytes, Nan, Inf, Count int
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1939/data/manifest.json")
	ok(e)
	var expected []expectedRow
	ok(json.Unmarshal(raw, &expected))
	data, e := os.ReadFile("/tmp/zs-resume/studies/1939/data/vectors.bin")
	ok(e)
	by := map[string]map[int]expectedRow{}
	for _, v := range expected {
		if by[v.Group] == nil {
			by[v.Group] = map[int]expectedRow{}
		}
		by[v.Group][v.Index] = v
	}
	type extRow struct {
		Name, Acc            string
		Coord, Shape         []int64
		Count, Nan, Pos, Neg uint64
		Lo, Hi               *string
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/1952/controls/expected.json")
	ok(e)
	var ext []extRow
	ok(json.Unmarshal(raw, &ext))
	byExt := map[string]map[string]extRow{}
	for _, v := range ext {
		if byExt[v.Name] == nil {
			byExt[v.Name] = map[string]extRow{}
		}
		byExt[v.Name][fmt.Sprint(v.Coord)] = v
	}
	trees := map[string]string{}
	// Install actual files into native immutable trees (all input bytes checked).
	// For the T5 shard arm align physical inner offsets using actual native Compose,
	// not a fabricated descriptor identity; default tree compose must keep it usable.
	install := func(a arrayRow, root string) {
		var ops []FileTreeOp
		dirs := map[string]bool{}
		for _, f := range a.Files {
			b, e := os.ReadFile(filepath.Join(root, a.Name, f.Path))
			ok(e)
			if len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
				t.Fatal("physical fixture identity", a.Name, f.Path)
			}
			key := a.Name + "/" + f.Path
			_, e = s.PutObject("source", key, b, "application/octet-stream", nil)
			ok(e)
			if a.Name == "t5-shard-edit" && f.Path != "zarr.json" {
				if len(b) < 68 {
					t.Fatal("actual shard")
				}
				ix := b[len(b)-68 : len(b)-4]
				if crc32.Checksum(ix, crc32.MakeTable(crc32.Castagnoli)) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
					t.Fatal("index")
				}
				type piece struct{ off, n int64 }
				var parts []piece
				for j := 0; j < 4; j++ {
					off, n := binary.LittleEndian.Uint64(ix[j*16:]), binary.LittleEndian.Uint64(ix[j*16+8:])
					if off != ^uint64(0) {
						if off > uint64(len(b)-68) || n > uint64(len(b)-68)-off {
							t.Fatal("actual shard bounds")
						}
						parts = append(parts, piece{int64(off), int64(n)})
					}
				}
				slices.SortFunc(parts, func(a, b piece) int {
					if a.off < b.off {
						return -1
					}
					if a.off > b.off {
						return 1
					}
					return 0
				})
				var ranges []ComposeRange
				at := int64(0)
				zero := 0
				add := func(off, n int64) {
					if n > 0 {
						x := n
						ranges = append(ranges, ComposeRange{Source: &zero, Offset: off, Length: &x})
					}
				}
				for _, x := range parts {
					add(at, x.off-at)
					add(x.off, x.n)
					at = x.off + x.n
				}
				add(at, int64(len(b))-at)
				dest := "aligned/" + key
				res, e := s.Compose(t.Context(), ComposeRequest{Version: 2, Bucket: "source", Key: dest, Sources: []ComposeSource{{Bucket: "source", Key: key}}, Ranges: ranges, CutAtRanges: true, SHA256: f.SHA256})
				ok(e)
				if res.SHA256 != f.SHA256 {
					t.Fatal("alignment")
				}
				key = dest
			}
			parent := filepath.ToSlash(filepath.Dir(f.Path))
			if parent != "." && !dirs[parent] {
				dirs[parent] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: parent, All: true})
			}
			from := ComposeSource{Bucket: "source", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: f.Path, All: true, From: &from, SHA256: f.SHA256})
		}
		id := newUUIDv7()
		x, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		ok(e)
		if x.Status != "committed" {
			t.Fatal("native tree create", x.Status)
		}
		trees[a.Name] = id
	}
	for _, a := range arrays {
		install(a, "/tmp/zs-resume/studies/1937/data")
	}
	for _, a := range extra {
		install(a, "/tmp/zs-resume/studies/1952/controls")
	}
	compareBounds := func(x ZarrFactRow, w []byte, big bool) {
		var have bool
		var lo, hi float32
		var pos, neg, nan uint64
		for len(w) > 0 {
			var k uint32
			if big {
				k = binary.BigEndian.Uint32(w)
			} else {
				k = binary.LittleEndian.Uint32(w)
			}
			w = w[4:]
			v := math.Float32frombits(k)
			if v != v {
				nan++
				continue
			}
			if math.IsInf(float64(v), 1) {
				pos++
			}
			if math.IsInf(float64(v), -1) {
				neg++
			}
			if !have || v < lo {
				lo = v
			}
			if !have || v > hi {
				hi = v
			}
			have = true
		}
		if x.NaNs != nan || x.PositiveInf != pos || x.NegativeInf != neg {
			t.Fatal("independent nonfinite counts")
		}
		if have {
			if x.Min == nil || x.Max == nil {
				t.Fatal("missing numeric bounds")
			}
			a, e := strconv.ParseFloat(*x.Min, 32)
			ok(e)
			b, e := strconv.ParseFloat(*x.Max, 32)
			ok(e)
			if float32(a) != lo || float32(b) != hi {
				t.Fatal("native minmax")
			}
		} else if x.Min != nil || x.Max != nil {
			t.Fatal("nan-only bounds")
		}
	}
	scan := func(name string, expectedCached int) {
		t.Helper()
		count, hits, missing, extentHits, contentHits := 0, 0, 0, 0, 0
		e := s.WalkZarrFacts(t.Context(), trees[name], 0, "", func(x ZarrFactRow) error {
			if x.Cached {
				hits++
				switch x.CacheKind {
				case "extent":
					extentHits++
				case "content":
					contentHits++
				default:
					t.Fatal("missing cache path")
				}
			}
			if !x.Present {
				missing++
			}
			count++
			if w := by[name]; w != nil {
				if len(x.Chunk) != 2 || x.Chunk[1] != 0 {
					return fmt.Errorf("actual coordinate")
				}
				v, yes := w[int(x.Chunk[0])]
				if !yes || x.Count != uint64(v.Count) || x.NaNs != uint64(v.Nan) || x.PositiveInf+x.NegativeInf != uint64(v.Inf) || x.NormSquaredUnits != v.Acc || x.NormUnitExponent != -298 {
					return fmt.Errorf("exact native norm %+v expected %+v", x, v)
				}
				compareBounds(x, data[v.Offset:v.Offset+v.Bytes], v.Endian == "big")
			} else {
				v, yes := byExt[name][fmt.Sprint(x.Chunk)]
				if !yes || !slices.Equal(x.Shape, v.Shape) || x.Count != v.Count || x.NaNs != v.Nan || x.PositiveInf != v.Pos || x.NegativeInf != v.Neg || x.NormSquaredUnits != v.Acc {
					return fmt.Errorf("extra rank/edge/fill oracle %+v expected %+v", x, v)
				}
				check := func(a, b *string) bool {
					if a == nil || b == nil {
						return a == nil && b == nil
					}
					v, e := strconv.ParseFloat(*a, 32)
					w, e2 := strconv.ParseFloat(*b, 32)
					return e == nil && e2 == nil && v == w
				}
				if !check(x.Min, v.Lo) || !check(x.Max, v.Hi) {
					return fmt.Errorf("extra bounds")
				}
			}
			return nil
		})
		ok(e)
		want := len(by[name])
		if want == 0 {
			want = len(byExt[name])
		}
		if count != want || expectedCached >= 0 && hits != expectedCached {
			t.Fatalf("actual facts roster %s hits=%d wanted=%d count=%d", name, hits, expectedCached, count)
		}
		if name == "t5-shard-edit" && expectedCached >= 0 && extentHits < 120 {
			t.Fatal("too many encoded reads", extentHits, contentHits)
		}
		t.Logf("native pinned array=%s actual facts=%d cache_hits=%d no_body_read_hits=%d content_read_hits=%d missing_fill=%d", name, count, hits, extentHits, contentHits, missing)
	}
	scan("t5-zstd-base", 0)
	scan("t5-zstd-edit", 123)
	scan("t5-shard-edit", 125)
	scan("bert-gzip-big", 0)
	scan("llama-raw", 0)
	scan("bert-shard-control", -1)
	scan("rank3", 0)
	scan("rank1", 0)
	scan("scalar", 0)
	// Shared disposable facts cache retains the original Parquet value decoder
	// and rejects an invalid payload rather than promoting/using it.
	pkey := factsKey{1, 2, 3, 4}
	pc := &colFacts{class: 'i', n: 2, nulls: 0, iv: []selIv{{keyInt(-1), keyInt(2)}}}
	s.facts.put(s, pkey, pc)
	if got := s.facts.get(s, pkey); got == nil || !bytes.Equal(got.encode(), pc.encode()) {
		t.Fatal("legacy fact roundtrip")
	}
	bad := factsKey{9, 8, 7}
	s.facts.putRaw(s, bad, []byte{2, 3})
	if got := s.facts.getValidated(s, bad, func(p []byte) bool { _, yes := zfDecodeFact(p, 1); return yes }); got != nil {
		t.Fatal("invalid array cache payload")
	}
	q, e := s.Verify(true)
	ok(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	scan("t5-zstd-edit", 125)
	if got := s.facts.get(s, pkey); got == nil || !bytes.Equal(got.encode(), pc.encode()) {
		t.Fatal("legacy persisted fact")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if e = s.WalkZarrFacts(ctx, trees["rank3"], 0, "", func(ZarrFactRow) error { return nil }); e == nil {
		t.Fatal("cancelled walk")
	}
}
