package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogIncumbentParquetLegacyBloom3264(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(root, "zs-pq-incumbent-bloom3264")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		dir, file, sha string
		selected       []int
	}{
		{"zs-pq-bloom3249", "data_index_bloom_encoding_stats.parquet", "66d53151197819919343972c997837845503ce82665c9c4481c866ef57dde0eb", []int{0}},
		{"zs-pq-bloom3249", "data_index_bloom_encoding_with_length.parquet", "d4b249e678359ba10739535ea04b082b193008baef157aadc18d20435c9c5fa5", []int{0}},
		{"zs-pq-bloom3254", "airport-zstd.parquet", "a4098b0f2415b6c7a23b781fa6941b6e206a62547d74ad13fdca26877afed8a5", []int{0, 2}},
		{"zs-pq-bloom3254", "airport-gzip.parquet", "84cf47b33aa2230fd5d454bf4f557fb3422c60fba55a168f49abd5a78f880505", []int{1, 3}},
	}
	count := 0
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join(root, x.dir, x.file))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.sha {
			t.Fatal("actual source")
		}
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		if e != nil {
			t.Fatal(e)
		}
		read := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
				return nil, fmt.Errorf("range")
			}
			return append([]byte(nil), b[off:off+n]...), nil
		}
		rs, n, e := pqProject(int64(len(b)), read, nil, x.selected)
		if e != nil {
			t.Fatal(e)
		}
		var dst []byte
		for _, p := range rs {
			if p.Source == nil {
				dst = append(dst, p.Data...)
			} else {
				dst = append(dst, b[p.Offset:p.Offset+*p.Length]...)
			}
		}
		if int64(len(dst)) != n {
			t.Fatal("project output extent")
		}
		g, e := repPQOpen(bytes.NewReader(dst), n, repPQLimits{})
		if e != nil {
			t.Fatal(e)
		}
		if len(g.RowGroups) != len(x.selected) {
			t.Fatal("actual selected groups")
		}
		for i, gi := range x.selected {
			for j, c := range f.RowGroups[gi].Chunks {
				d := g.RowGroups[i].Chunks[j]
				off, ln := c.Bloom[0], c.Bloom[1]
				if off < 0 {
					if d.Bloom[0] >= 0 {
						t.Fatal("invented filter")
					}
					continue
				}
				if ln < 0 {
					ln, e = pqProjectLegacyBloomLength(read, off, f.FooterOff)
					if e != nil || ln <= 0 {
						t.Fatal("actual legacy length", e, ln)
					}
				}
				o, z := d.Bloom[0], d.Bloom[1]
				if o < 4 || z != ln || !bytes.Equal(b[off:off+ln], dst[o:o+z]) {
					t.Fatal("actual filter not preserved", x.file, gi, j, off, ln, o, z)
				}
				count++
			}
		}
		if e = os.WriteFile(filepath.Join(out, x.file), dst, 0600); e != nil {
			t.Fatal(e)
		}
		t.Logf("actual incumbent %s projected=%d bytes=%d source groups=%v", x.file, len(g.RowGroups), n, x.selected)
	}
	if count != 30 {
		t.Fatal("filter coverage", count)
	}
}
