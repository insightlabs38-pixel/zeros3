package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func sketch127Pack(t *testing.T, s *Store, paths []string, limit int, compress bool) (*packState, packUsage) {
	t.Helper()
	all := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if limit > 0 && len(b) > limit {
			b = b[:limit]
		}
		c := newCDCChunker(bytes.NewReader(b))
		for {
			v, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(v)
			if all[h] == nil {
				all[h] = bytes.Clone(v)
				batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
			}
		}
		c.release()
	}
	read := func(h [32]byte) ([]byte, error) {
		b := all[h]
		if b == nil {
			return nil, fmt.Errorf("missing source")
		}
		return b, nil
	}
	comp := newBlockCompressor(compress, 0)
	path, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, comp)
	if e != nil {
		t.Fatal(e)
	}
	info, es, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	info, e = s.publishPack(tierHot, path, es)
	if e != nil {
		t.Fatal(e)
	}
	var codecs [256]int
	var u packUsage
	u.idx = 0
	u.tier = tierHot
	u.Size = info.size
	u.ID = info.id
	u.Tier = "hot"
	for _, v := range es {
		codecs[v.codec]++
		if isPackDict(v.codec) {
			continue
		}
		u.Records++
		u.LogicalBytes += int64(v.logical)
		if v.codec != packCodecRaw {
			u.CompressedRecs++
		}
	}
	t.Logf("pack input=%d stored=%d records=%d raw=%d static=%d deflate=%d numeric=%d rel=%d rel2=%d identity=%s", u.LogicalBytes, info.size, u.Records, codecs[packCodecRaw], codecs[packCodecStatic], codecs[packCodecDeflate], codecs[packCodecNum], codecs[packCodecRel], codecs[packCodecRel2], info.id)
	st := s.packSnap()
	for i, v := range st.packs {
		if v.id == info.id {
			u.idx = int32(i)
			return st, u
		}
	}
	t.Fatal("published pack not in native locator")
	return nil, u
}
func sketch127Digest(k *packSketch) [32]byte {
	h := sha256.New()
	var b [16]byte
	for _, r := range k.recs {
		h.Write(r[:])
	}
	for _, s := range k.segs {
		binary.LittleEndian.PutUint64(b[:], s.h)
		binary.LittleEndian.PutUint32(b[8:], uint32(s.rec))
		binary.LittleEndian.PutUint32(b[12:], math.Float32bits(s.cost))
		h.Write(b[:])
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}
func TestBacklogSketch127(t *testing.T) {
	root := os.Getenv("ZEROS3_SKETCH127_ROOT")
	wheel, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheel) < 6 {
		t.Fatal(e)
	}
	for _, c := range []struct {
		name     string
		paths    []string
		limit    int
		compress bool
		raw      float64
	}{
		{"text-reference", []string{filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"), filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")}, 6 << 20, true, 1},
		{"text-raw", []string{filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat")}, 8 << 20, false, .75},
		{"numeric", []string{filepath.Join(root, "arrays108", "fixtures", "ersst-sst-hold-4-180.bin"), filepath.Join(root, "arrays108", "fixtures", "rasm-tair-hold-8-275.bin")}, 0, true, 1},
		{"wheel-reference", wheel, 0, true, 1},
		{"wheel-raw", wheel, 0, false, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			st, u := sketch127Pack(t, s, c.paths, c.limit, c.compress)
			expect, e := st.sketch(u, c.raw)
			if e != nil {
				t.Fatal(e)
			}
			digest := sketch127Digest(expect)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), heat93CPU()
			for range 5 {
				k, e := st.sketch(u, c.raw)
				if e != nil || sketch127Digest(k) != digest || len(k.recs) != len(expect.recs) || len(k.segs) != len(expect.segs) {
					t.Fatalf("exact sketch %v", e)
				}
			}
			runtime.ReadMemStats(&b)
			t.Logf("records=%d segments=%d sketch=%x alloc_per=%.1f allocs_per=%.1f CPU=%s wall=%s", len(expect.recs), len(expect.segs), digest, float64(b.TotalAlloc-a.TotalAlloc)/5, float64(b.Mallocs-a.Mallocs)/5, heat93CPU()-cpu, time.Since(at))
		})
	}
}
