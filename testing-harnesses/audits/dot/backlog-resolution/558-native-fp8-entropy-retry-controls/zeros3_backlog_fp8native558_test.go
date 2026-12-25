package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var backlogFP8Retry558 bool

type fp8558Sample struct{ Model, File, SHA256 string }

func TestBacklogFP8Native558(t *testing.T) {
	defer func() { backlogFP8Retry558 = false }()
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	dataDir := os.Getenv("ZEROS3_BACKLOG_557_ROOT")
	meta, e := os.ReadFile(filepath.Join(dataDir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var ms []fp8558Sample
	if e = json.Unmarshal(meta, &ms); e != nil {
		t.Fatal(e)
	}
	families := map[string][][]byte{}
	for _, v := range ms {
		b, e := os.ReadFile(filepath.Join(dataDir, v.File))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
			t.Fatal("actual pinned slice identity", v.File)
		}
		families[v.Model] = append(families[v.Model], b)
	}
	for _, v := range []struct{ name, path string }{
		{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"Go", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}, {"DEX", "dex111-corpus/calendar-25.dex"}, {"archive", "elf116-corpus/zstd-1.5.6.tar.gz"},
	} {
		b, e := os.ReadFile(filepath.Join(root, v.path))
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 3; i++ {
			off := i * (len(b) - (64 << 10)) / 2
			families[v.name] = append(families[v.name], b[off:off+64<<10])
		}
	}
	names := make([]string, 0, len(families))
	for k := range families {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, family := range names {
		t.Run(family, func(t *testing.T) {
			expected := map[[32]byte][]byte{}
			var batch []compactCandidate
			for _, b := range families[family] {
				h := sha256.Sum256(b)
				if _, ok := expected[h]; ok {
					continue
				}
				expected[h] = b
				batch = append(batch, compactCandidate{sum: h, size: int64(len(b))})
			}
			slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			raw, e := s.newPackBuilder(tierHot, nil, len(batch))
			if e != nil {
				t.Fatal(e)
			}
			for _, c := range batch {
				raw.Add(c.sum, expected[c.sum])
			}
			path, ent, e := raw.Finish()
			if e != nil {
				t.Fatal(e)
			}
			orig, e := s.publishPack(tierHot, path, ent)
			if e != nil {
				t.Fatal(e)
			}
			read := func(h [32]byte) ([]byte, error) {
				b, e := s.casRead(h)
				if e == nil && !bytes.Equal(b, expected[h]) {
					e = fmt.Errorf("exact source mismatch")
				}
				return b, e
			}
			for rep := 0; rep < 3; rep++ {
				for _, wide := range []bool{rep%2 == 1, rep%2 == 0} {
					backlogFP8Retry558 = wide
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					comp := newBlockCompressor(true, 0)
					out, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, comp)
					wall := time.Since(at)
					runtime.ReadMemStats(&after)
					if e != nil {
						t.Fatal(e)
					}
					seen := map[[32]byte]bool{}
					codes := map[byte]int{}
					info, _, e := verifyPackFileWhile(out, func(r packEntry, logical, stored []byte) bool {
						if !bytes.Equal(logical, expected[r.sha]) {
							return false
						}
						seen[r.sha] = true
						codes[r.codec]++
						return true
					})
					if e != nil || len(seen) != len(batch) {
						t.Fatal("actual verified native stage", e, len(seen))
					}
					t.Logf("family=%s rep=%d broad=%v records=%d raw_pack=%d native_pack=%d wall=%s alloc=%d codecs=%v", family, rep, wide, len(batch), orig.size, info.size, wall, after.TotalAlloc-before.TotalAlloc, codes)
					if e = os.Remove(out); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
