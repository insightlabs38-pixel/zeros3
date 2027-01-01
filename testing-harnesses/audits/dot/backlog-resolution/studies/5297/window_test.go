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

type window5297 struct {
	File, Variable string
	Lo, Hi         []int64
	Bytes          int64
	SHA256         string
}

func TestCDFWindows5297(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	f, e := os.Open(filepath.Join(root, "studies/5295/out/windows.json.gz"))
	must5293(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	must5293(t, e)
	defer z.Close()
	var rows []window5297
	must5293(t, json.NewDecoder(z).Decode(&rows))
	files := map[string]*os.File{}
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	metas := map[string]CDFMetadata{}
	sizes := map[string]int64{}
	count, empty := 0, 0
	for _, q := range rows {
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
			t.Fatal(q.Variable)
		}
		h := sha256.New()
		var n int64
		must5293(t, CDFReadWindow(context.Background(), f, sizes[q.File], m.Version, *v, q.Lo, q.Hi, q.Bytes, func(b []byte) error { n += int64(len(b)); _, e := h.Write(b); return e }))
		if n != q.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 {
			t.Fatal("window", q, n)
		}
		if q.Bytes == 0 {
			empty++
		}
		count++
	}
	if count != 750 || empty != 117 || len(files) != 26 {
		t.Fatal(count, empty, len(files))
	}
	t.Logf("actual files=%d windows=%d empty=%d exact raw projected bytes/sha", len(files), count, empty)
}
