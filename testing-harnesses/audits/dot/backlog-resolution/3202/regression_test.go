package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeGeoSemantic3202(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var xs []struct {
		File, Codec, Page string
		WireSHA           string `json:"wire_sha"`
		Groups            []struct {
			Group, Rows, NonNull int
			ValueSHA             string `json:"value_sha"`
			LevelsSHA            string `json:"levels_sha"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3201/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	groups, total := 0, 0
	for _, x := range xs {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-geo-semantic3201", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual source identity")
		}
		rd := bytes.NewReader(b)
		lim := repPQLimits{}.norm()
		f, e := repPQOpen(rd, int64(len(b)), lim)
		must(e)
		if len(f.RowGroups) != len(x.Groups) {
			t.Fatal("actual groups")
		}
		pages, work := 10000, int64(64<<20)
		for i, g := range x.Groups {
			h, l := sha256.New(), sha256.New()
			v, rows := 0, 0
			must(geoSemanticContent3202(rd, f, &f.RowGroups[i].Chunks[0], lim, &pages, &work, func(r []byte) error { h.Write(r); v++; return nil }, func(r []byte, n int) error { l.Write(r); rows += n; return nil }))
			if v != g.NonNull || rows != g.Rows || fmt.Sprintf("%x", h.Sum(nil)) != g.ValueSHA || fmt.Sprintf("%x", l.Sum(nil)) != g.LevelsSHA {
				t.Fatal("actual semantic group", x.File, i)
			}
			groups++
			total += v
		}
		t.Logf("actual %s semantic groups=%d pages=%d decoded page work=%d", x.File, len(x.Groups), 10000-pages, (64<<20)-work)
	}
	if groups != 64 {
		t.Fatal("actual semantic coverage", groups, total)
	}
}
