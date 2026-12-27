package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"runtime"
	"slices"
	"testing"
	"time"
)

type hostSource2199 struct {
	f    *os.File
	n    int64
	read int64
}

func (h *hostSource2199) size() int64 { return h.n }
func (h *hostSource2199) readAt(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > h.n || n > h.n-off {
		return nil, fmt.Errorf("source range")
	}
	b := make([]byte, n)
	x, e := h.f.ReadAt(b, off)
	h.read += int64(x)
	return b, e
}
func cuts2199(a *arrayNode, c []int64, src arraySrc) []int64 {
	sh := a.chain.ab.shard
	per := make([]int64, len(c))
	for i := range per {
		per[i] = a.chunk[i] / sh.inner[i]
	}
	var st arrayReadStats
	ix, e := a.readShardIndex(src, sh, per, &st)
	if e != nil {
		return nil
	}
	isz := sh.indexSize(arrayProd(per))
	var cuts []int64
	if sh.atStart {
		cuts = append(cuts, isz)
	} else {
		cuts = append(cuts, src.size()-isz)
	}
	for j := 0; j < len(ix); j += 2 {
		if ix[j] == arrayEmpty && ix[j+1] == arrayEmpty || ix[j] > uint64(src.size()) || ix[j+1] > uint64(src.size())-ix[j] {
			continue
		}
		cuts = append(cuts, int64(ix[j]), int64(ix[j]+ix[j+1]))
	}
	slices.Sort(cuts)
	return slices.Compact(cuts)
}
func piecesReader2199(src io.ReaderAt, size int64, cuts []int64, buf []byte, put func([32]byte, []byte) error) ([]FileTreePiece, error) {
	var out []FileTreePiece
	at := int64(0)
	ends := append(slices.Clone(cuts), size)
	for _, end := range ends {
		if end <= at || end > size {
			continue
		}
		r := io.NewSectionReader(src, at, end-at)
		valid := 0
		for at < end {
			want := int(min(end-at, int64(len(buf))))
			if valid < want {
				if _, e := io.ReadFull(r, buf[valid:want]); e != nil {
					return nil, e
				}
			}
			n := findCDCBoundary(buf[:want])
			c := buf[:n:n]
			if volIsZero(c) {
				if k := len(out); k > 0 && out[k-1].SHA256 == "" {
					out[k-1].Length += int64(n)
				} else {
					out = append(out, FileTreePiece{Length: int64(n)})
				}
			} else {
				sum := sha256.Sum256(c)
				if e := put(sum, bytes.Clone(c)); e != nil {
					return nil, e
				}
				out = append(out, FileTreePiece{SHA256: hex.EncodeToString(sum[:]), Length: int64(n)})
			}
			valid = copy(buf, buf[n:want])
			at += int64(n)
		}
	}
	return out, nil
}
func TestBacklogNativeArrayPieceStreaming2199(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/2198"
	var manifest struct {
		Files map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	nodes := map[string]*arrayNode{}
	for _, name := range []string{"go", "compile", "engine", "weather"} {
		raw, e := os.ReadFile(root + "/data/" + name + "/zarr.json")
		must(e)
		a, e := parseArrayNode(name, raw)
		must(e)
		nodes[name] = a
	}
	names := slices.Sorted(maps2Keys(manifest.Files))
	expected := map[string][]FileTreePiece{}
	scratch := make([]byte, cdcMaxChunkSize)
	for rep := 0; rep < 4; rep++ {
		for j := 0; j < 2; j++ {
			arm := (j + rep) % 2
			if rep == 0 {
				arm = j
			}
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var total, logical int64
			for _, name := range names {
				p := root + "/data/" + name
				w := manifest.Files[name]
				var pieces []FileTreePiece
				var cuts []int64
				d := path.Dir(name)
				for nodes[d] == nil && d != "." {
					d = path.Dir(d)
				}
				node := nodes[d]
				var cell []int64
				var shard bool
				if node != nil && node.opaque == "" && node.chain.ab.shard != nil {
					cell, shard = node.cellOf(name[len(d)+1:])
				}
				keep := map[[32]byte][]byte{}
				sink := func(sum [32]byte, raw []byte) error {
					if sha256.Sum256(raw) != sum {
						return fmt.Errorf("piece identity")
					}
					keep[sum] = raw
					return nil
				}
				if arm == 0 {
					b, e := os.ReadFile(p)
					must(e)
					if shard {
						cuts = arrayShardCuts(node, cell, b)
					}
					pieces, e = arrayPieces(b, cuts, sink)
					must(e)
					total += int64(len(b))
				}
				if arm == 1 {
					f, e := os.Open(p)
					must(e)
					hs := &hostSource2199{f: f, n: w.Bytes}
					if shard {
						cuts = cuts2199(node, cell, hs)
					}
					pieces, e = piecesReader2199(f, w.Bytes, cuts, scratch, sink)
					f.Close()
					must(e)
					total += w.Bytes + hs.read
				}
				// The sink intentionally retains every actual piece until the next file.
				h := sha256.New()
				var n int64
				zero := make([]byte, 32768)
				for _, q := range pieces {
					if q.SHA256 == "" {
						for m := q.Length; m > 0; m -= min(m, int64(len(zero))) {
							h.Write(zero[:min(m, int64(len(zero)))])
						}
					} else {
						var key [32]byte
						raw, e := hex.DecodeString(q.SHA256)
						must(e)
						copy(key[:], raw)
						v := keep[key]
						if int64(len(v)) != q.Length || sha256.Sum256(v) != key {
							t.Fatal("retained piece identity")
						}
						h.Write(v)
					}
					n += q.Length
				}
				if n != w.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != w.SHA256 {
					t.Fatal("exact full native chunk bytes", name)
				}
				if rep == 0 && arm == 0 {
					expected[name] = pieces
				} else if !slices.Equal(expected[name], pieces) {
					t.Fatal("native piece geometry", name)
				}
				logical += n
			}
			runtime.ReadMemStats(&z)
			t.Logf("exact array piece geometry arm=%d rep=%d files=%d physical=%d read=%d alloc=%d wall=%v scratch=%d", arm, rep, len(names), logical, total, z.TotalAlloc-a.TotalAlloc, time.Since(start), len(scratch))
		}
	}
	// Raw large unsharded actual compiler verifies exact CDC when no cut table exists.
	p := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile"
	raw, e := os.ReadFile(p)
	must(e)
	a, e := arrayPieces(raw, nil, func(_ [32]byte, _ []byte) error { return nil })
	must(e)
	f, e := os.Open(p)
	must(e)
	b2, e := piecesReader2199(f, int64(len(raw)), nil, scratch, func(_ [32]byte, _ []byte) error { return nil })
	f.Close()
	must(e)
	if !slices.Equal(a, b2) {
		t.Fatal("large unsharded actual compiler geometry")
	}
}
