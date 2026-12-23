package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogLocator85RealScale(t *testing.T) {
	root := os.Getenv("ZEROS3_LOC85_ROOT")
	if root == "" {
		t.Fatal("actual corpus root required")
	}
	var files []string
	for _, r := range []string{"410606201f1b97f87b007ecedd0cd6629031b185", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		files = append(files, filepath.Join(root, "exe71", r, "zeros3"))
	}
	files = append(files, filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	sources, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(sources)
	files = append(files, sources...)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var levels []*locIndex
	var checks []struct {
		id [32]byte
		b  []byte
	}
	const per = 250000
	const target = 2000000
	var builder *packBuilder
	var seen map[[32]byte]bool
	total := 0
	finish := func() {
		if builder == nil {
			return
		}
		path, entries, e := builder.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		_, rows, e := loadPackFile(info.path)
		if e != nil || !slices.Equal(rows, entries) {
			t.Fatal("published exact index", e)
		}
		recs := make([]locRec, len(rows))
		for i := range rows {
			recs[i] = mkLocRec(&rows[i], uint32(len(levels)+1), tierHot)
		}
		levels = append(levels, buildLocIndexF(recs, func(a, b *locRec) { t.Fatal("unexpected clash") }, true))
		t.Logf("physical pack %d rows=%d bytes=%d cumulative=%d", len(levels), len(rows), info.size, total)
		builder = nil
		seen = nil
	}
	for _, path := range files {
		if total >= target {
			break
		}
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+64 <= len(data) && total < target; off += 64 {
			if builder == nil {
				builder, e = s.newPackBuilder(tierHot, nil, per)
				if e != nil {
					t.Fatal(e)
				}
				seen = make(map[[32]byte]bool, per)
			}
			q := data[off : off+64]
			id := sha256.Sum256(q)
			if seen[id] {
				continue
			}
			seen[id] = true
			builder.Add(id, q)
			total++
			if total%20000 == 0 {
				checks = append(checks, struct {
					id [32]byte
					b  []byte
				}{id, bytes.Clone(q)})
			}
			if builder.Records() == per {
				finish()
			}
		}
	}
	finish()
	if total < 1200000 {
		t.Fatalf("insufficient real scale: %d", total)
	}
	s.locMergeWait()
	for _, p := range checks {
		b, e := s.casRead(p.id)
		if e != nil || !bytes.Equal(b, p.b) {
			t.Fatal("native locator bytes differ", e)
		}
	}
	locator85Panel(t, levels, false)
}
