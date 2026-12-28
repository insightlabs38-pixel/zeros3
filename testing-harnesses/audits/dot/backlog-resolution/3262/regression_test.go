package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogIncumbentParquetProjectionMetadata3262(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(root, "zs-pq-incumbent3262")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		dir, file, sha string
		groups         [][]int
	}{
		{"zs-geo-metadata3261", "split-v1.1.0.parquet", "1a3d74f0eb01eaa4a9ebcf14c36895d28eba58d5b97abb79283f806f60287218", [][]int{{}, {0}, {1}, {1, 2}, {0, 1, 2, 3, 4}}},
		{"zs-geo-metadata3261", "split-v2.0.0.parquet", "1d6f0d994a1a9ef90582789f3ba993f02e3dd3220ed7a3ed6fed9887dd90c964", [][]int{{}, {0}, {1}, {1, 2}, {0, 1, 2, 3, 4}}},
		{"zs-pq-bloom3249", "data_index_bloom_encoding_stats.parquet", "66d53151197819919343972c997837845503ce82665c9c4481c866ef57dde0eb", [][]int{{0}}},
		{"zs-pq-bloom3249", "data_index_bloom_encoding_with_length.parquet", "d4b249e678359ba10739535ea04b082b193008baef157aadc18d20435c9c5fa5", [][]int{{0}}},
	}
	for _, c := range cases {
		b, e := os.ReadFile(filepath.Join(root, c.dir, c.file))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != c.sha {
			t.Fatal("actual input pin")
		}
		for i, sel := range c.groups {
			rs, n, e := pqProject(int64(len(b)), func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
					return nil, fmt.Errorf("range")
				}
				return append([]byte(nil), b[off:off+n]...), nil
			}, nil, sel)
			if e != nil {
				t.Fatal(c.file, sel, e)
			}
			var v []byte
			for _, r := range rs {
				if r.Source == nil {
					v = append(v, r.Data...)
					continue
				}
				if *r.Source != 0 || r.Length == nil {
					t.Fatal("source range")
				}
				v = append(v, b[r.Offset:r.Offset+*r.Length]...)
			}
			if int64(len(v)) != n {
				t.Fatal("project output length")
			}
			p := filepath.Join(out, fmt.Sprintf("%s-%d.parquet", c.file, i))
			if e = os.WriteFile(p, v, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("incumbent actual %s selection=%v bytes=%d SHA=%x", c.file, sel, n, sha256.Sum256(v))
		}
	}
}
