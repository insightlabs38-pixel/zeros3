package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogIncumbentParquetRenameMetadata3282(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(base, "zs-pq-renames3282")
	must(os.MkdirAll(out, 0700))
	cases := []struct {
		dir, file, sha string
		rename         map[string]string
	}{
		{"zs-geo-metadata3261", "split-v1.1.0.parquet", "1a3d74f0eb01eaa4a9ebcf14c36895d28eba58d5b97abb79283f806f60287218", map[string]string{"name": "country", "geometry": "geom", "bbox": "extent"}},
		{"zs-geo-metadata3261", "split-v2.0.0.parquet", "1d6f0d994a1a9ef90582789f3ba993f02e3dd3220ed7a3ed6fed9887dd90c964", map[string]string{"name": "country", "geometry": "geom"}},
		{"zs-pq-pandas3266", "positive.parquet", "09d7d9e32b392cccf7946821d5ca8b11825ad17ad41eaab3239df88cba045ff7", map[string]string{"iata": "airport_code", "state": "region_code"}},
		{"zs-pq-pandas3266", "physical-range.parquet", "867c427bed28221c0fac5cdbd9253a7c5617c54a3ccdc572912c46c682eb9d55", map[string]string{"iata": "airport_code", "station-id": "ordinal"}},
	}
	var rich []struct{ Mode, File, SHA string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3274/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rich))
	for _, r := range rich {
		if r.Mode == "collision" {
			cases = append(cases, struct {
				dir, file, sha string
				rename         map[string]string
			}{"zs-pq-pandas-rich3274", r.File, r.SHA, map[string]string{"station-id": "station_number", "region": "region_code", "detail": "details"}})
		}
	}
	if len(cases) != 5 {
		t.Fatal("actual cases")
	}
	for _, c := range cases {
		b, e := os.ReadFile(filepath.Join(base, c.dir, c.file))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != c.sha {
			t.Fatal("actual source")
		}
		read := func(off, n int64) ([]byte, error) { return slices.Clone(b[off : off+n]), nil }
		m, e := pqReadMeta(int64(len(b)), read, 0)
		must(e)
		m.rename = c.rename
		rs, n, e := m.project(read, nil, nil)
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
		must(os.WriteFile(filepath.Join(out, c.file), v, 0600))
		t.Logf("actual incumbent rename %s bytes=%d SHA=%x", c.file, n, sha256.Sum256(v))
	}
}
