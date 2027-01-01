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

type wideRef5304 struct {
	Name             string
	Bytes, Allocated int64
	PrefixSHA        string `json:"prefix_sha"`
	Queries          []struct {
		Variable string
		Point    []int64
		WireSHA  string `json:"wire_sha"`
	}
}

func TestNativeCDFWide5304(t *testing.T) {
	base := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(base, "studies/5298/out/wide.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []wideRef5304
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	stat, e := w.SyncDir("/tmp/zs-netcdf5298-wide", "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	if e != nil || stat.BytesRead > 1<<20 {
		t.Fatal("sparse import", stat, e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	ctx := context.Background()
	total, beyond := 0, 0
	for _, x := range rows {
		f, e := r.Open(x.Name)
		if e != nil || f.Info.Size != x.Bytes {
			t.Fatal("source size", x.Name, e)
		}
		prefix := make([]byte, 4096)
		if n, e := f.ReadAt(prefix, 0); e != nil || n != len(prefix) || fmt.Sprintf("%x", sha256.Sum256(prefix)) != x.PrefixSHA {
			t.Fatal("actual header prefix", x.Name, e)
		}
		c, e := s.FileTreeOpenClassicCDF(ctx, root.Tree, root.Gen, x.Name, 4096)
		if e != nil {
			t.Fatal(e)
		}
		info := c.Info()
		m := info.Metadata
		if len(m.Variables) != 1 || m.Variables[0].Raw < 1<<32 || info.FileBytes != x.Bytes {
			t.Fatal("wide schema")
		}
		v := m.Variables[0]
		for _, q := range x.Queries {
			off, n, e := v.PointExtent(m.Version, q.Point)
			if e != nil {
				t.Fatal(e)
			}
			if off > 1<<32 {
				beyond++
			}
			hi := append([]int64(nil), q.Point...)
			hi[0]++
			h := sha256.New()
			var got int64
			if e = c.ReadWindow(ctx, q.Variable, q.Point, hi, n, func(b []byte) error { got += int64(len(b)); _, e := h.Write(b); return e }); e != nil || got != n || fmt.Sprintf("%x", h.Sum(nil)) != q.WireSHA {
				t.Fatal("actual selected", x.Name, q.Point, e)
			}
			total++
			t.Logf("%s logical=%d native_import_read=%d selected offset=%d bytes=%d", x.Name, x.Bytes, stat.BytesRead, off, n)
		}
		calls := 0
		if e = c.ReadWindow(ctx, v.Name, []int64{0}, v.Shape, 1<<20, func([]byte) error { calls++; return nil }); e == nil || calls != 0 {
			t.Fatal("whole cap")
		}
		c.Close()
	}
	if total != 6 || beyond != 4 {
		t.Fatal("wide count", total, beyond)
	}
}
