package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type q5301 struct {
	File, Variable, Case string
	Lo, Hi               []int64
	Bytes                int64
	SHA256               string
}

func TestCDFFusedExtent5301(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	f, e := os.Open(filepath.Join(root, "studies/5295/out/windows.json.gz"))
	must5293(t, e)
	z, e := gzip.NewReader(f)
	must5293(t, e)
	var small []q5301
	must5293(t, json.NewDecoder(z).Decode(&small))
	z.Close()
	f.Close()
	b, e := os.ReadFile(filepath.Join(root, "studies/5301/out/large-windows.json"))
	must5293(t, e)
	var large []q5301
	must5293(t, json.Unmarshal(b, &large))
	files := map[string]*os.File{}
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	metas := map[string]CDFMetadata{}
	sizes := map[string]int64{}
	for _, group := range []struct {
		name string
		rows []q5301
	}{{"small", small}, {"large", large}} {
		var baseCalls, newCalls, bytesTotal int64
		for _, q := range group.rows {
			f := files[q.File]
			if f == nil {
				p := filepath.Join("/tmp/zs-netcdf5292-originals", q.File)
				if _, e := os.Stat(p); os.IsNotExist(e) {
					p = filepath.Join("/tmp/zs-netcdf5292-produced", q.File)
				}
				f, e = os.Open(p)
				must5293(t, e)
				st, e := f.Stat()
				must5293(t, e)
				files[q.File] = f
				sizes[q.File] = st.Size()
				m, e := ParseClassicCDF(f, st.Size(), 16<<20)
				must5293(t, e)
				metas[q.File] = m
			}
			m := metas[q.File]
			var v *CDFVariable
			for i := range m.Variables {
				if m.Variables[i].Name == q.Variable {
					v = &m.Variables[i]
					break
				}
			}
			if v == nil {
				t.Fatal("missing variable")
			}
			r := &counted5293{r: f}
			h := sha256.New()
			must5293(t, CDFReadWindow(context.Background(), r, sizes[q.File], m.Version, *v, q.Lo, q.Hi, q.Bytes, func(b []byte) error { _, e := h.Write(b); return e }))
			if fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 || r.bytes != q.Bytes {
				t.Fatal("baseline", q)
			}
			rr := &counted5293{r: f}
			h.Reset()
			must5293(t, cdfFusedWindow5301(context.Background(), rr, sizes[q.File], m.Version, *v, q.Lo, q.Hi, q.Bytes, func(b []byte) error { _, e := h.Write(b); return e }))
			if fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 || rr.bytes != q.Bytes {
				t.Fatal("fused", q)
			}
			baseCalls += r.calls
			newCalls += rr.calls
			bytesTotal += rr.bytes
			if group.name == "large" {
				t.Logf("%s %s %s bytes=%d base=%d fused=%d", q.File, q.Variable, q.Case, q.Bytes, r.calls, rr.calls)
			}
		}
		t.Logf("TOTAL %s cases=%d bytes=%d base_calls=%d fused_calls=%d", group.name, len(group.rows), bytesTotal, baseCalls, newCalls)
	}
}
