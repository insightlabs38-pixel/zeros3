package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogIncumbentParquetColumnMetadata3278(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(base, "zs-pq-columns3278")
	must(os.MkdirAll(out, 0700))
	cases := []struct {
		dir, file, sha string
		columns        [][]string
	}{
		{"zs-geo-metadata3261", "split-v1.1.0.parquet", "1a3d74f0eb01eaa4a9ebcf14c36895d28eba58d5b97abb79283f806f60287218", [][]string{{"name", "geometry"}, {"name"}, {"geometry", "bbox"}, {"bbox"}}},
		{"zs-geo-metadata3261", "split-v2.0.0.parquet", "1d6f0d994a1a9ef90582789f3ba993f02e3dd3220ed7a3ed6fed9887dd90c964", [][]string{{"name", "geometry"}, {"name"}, {"geometry"}}},
	}
	// Read exact pinned pandas source hashes from actual manifest (no re-encode).
	pins := map[string]string{"positive": "09d7d9e32b392cccf7946821d5ca8b11825ad17ad41eaab3239df88cba045ff7", "physical-range": "867c427bed28221c0fac5cdbd9253a7c5617c54a3ccdc572912c46c682eb9d55", "multi": "dc6b9a8fed11b65511e299a6a763da2acabb36395caf62eea7dfd9b2cfca4a96"}
	for _, name := range []string{"positive", "physical-range", "multi"} {
		cols := [][]string{{"iata", "state"}, {"iata", "latitude"}}
		if name == "physical-range" {
			cols = append(cols, []string{"iata", "station-id"})
		}
		if name == "multi" {
			cols = append(cols, []string{"iata", "region"}, []string{"iata", "region", "station"})
		}
		cases = append(cases, struct {
			dir, file, sha string
			columns        [][]string
		}{"zs-pq-pandas3266", name + ".parquet", pins[name], cols})
	}
	for _, c := range cases {
		b, e := os.ReadFile(filepath.Join(base, c.dir, c.file))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != c.sha {
			t.Fatal("actual source")
		}
		for i, cols := range c.columns {
			rs, n, e := pqProject(int64(len(b)), func(off, n int64) ([]byte, error) { return slices.Clone(b[off : off+n]), nil }, cols, nil)
			must(e)
			var v []byte
			for _, r := range rs {
				if r.Source == nil {
					v = append(v, r.Data...)
				} else {
					v = append(v, b[r.Offset:r.Offset+*r.Length]...)
				}
			}
			if int64(len(v)) != n {
				t.Fatal("actual output extent")
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%d.parquet", c.file, i)), v, 0600))
			t.Logf("actual incumbent %s columns=%v bytes=%d SHA=%x", c.file, cols, n, sha256.Sum256(v))
		}
	}
}
