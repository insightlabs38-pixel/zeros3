package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGeneralizedTabixPreflight4110(t *testing.T) {
	for _, f := range []struct {
		rec, env, index string
		want            int
	}{{"4097", "ZS4110_TBI", "intervals.bed.gz.tbi", 144}, {"4108", "ZS4110_CSI", "intervals.bed.gz.csi", 168}} {
		var m struct {
			Cases []struct {
				Reference, SHA   string
				Start, End, Rows int64
				Linear           bool
			}
		}
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + f.rec + "/out/result.json")
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &m); e != nil {
			t.Fatal(e)
		}
		dir := os.Getenv(f.env)
		raw, e := os.ReadFile(filepath.Join(dir, "intervals.bed.gz"))
		if e != nil {
			t.Fatal(e)
		}
		idx, e := os.ReadFile(filepath.Join(dir, f.index))
		if e != nil {
			t.Fatal(e)
		}
		s := Store{files: map[string][]byte{"/data": raw, "/index": idx}, root: [32]byte{1}}
		lim := TabixBEDLimits{64 << 20, 8 << 20, 1 << 20, 1000000, 4096}
		ctx := context.Background()
		v, e := s.FileTreeOpenTabixBED(ctx, "test", 1, "/data", "/index", s.root, lim)
		if e != nil {
			t.Fatal(f.rec, e)
		}
		n := 0
		for _, q := range m.Cases {
			if f.rec == "4097" && !q.Linear {
				continue
			}
			r, e := v.Query(ctx, q.Reference, q.Start, q.End, 64<<20, 32<<20)
			if e != nil || r.Rows != q.Rows || fmt.Sprintf("%x", sha256.Sum256(r.Bytes)) != q.SHA {
				t.Fatalf("%s query %+v got %d %v", f.rec, q, r.Rows, e)
			}
			n++
		}
		if n != f.want {
			t.Fatal("query coverage", f.rec, n)
		}
		if r, e := v.Query(ctx, m.Cases[0].Reference, 0, v.geometry.capacity+1, 64<<20, 32<<20); e == nil || len(r.Bytes) != 0 {
			t.Fatal("geometry bound")
		}
		t.Logf("actual %s count=%d capacity=%d depth=%d", f.rec, n, v.geometry.capacity, v.geometry.depth)
		v.Close()
	}
}
