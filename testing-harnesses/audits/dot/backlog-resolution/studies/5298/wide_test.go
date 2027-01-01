package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type wide5298 struct {
	Name             string
	Bytes, Allocated int64
	PrefixSHA        string `json:"prefix_sha"`
	Queries          []struct {
		Variable string
		Point    []int64
		WireSHA  string `json:"wire_sha"`
	}
}

func TestCDFWide5298(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(root, "studies/5298/out/wide.json"))
	must5293(t, e)
	var rows []wide5298
	must5293(t, json.Unmarshal(b, &rows))
	beyond := 0
	for _, r := range rows {
		f, e := os.Open(filepath.Join("/tmp/zs-netcdf5298-wide", r.Name))
		must5293(t, e)
		st, e := f.Stat()
		must5293(t, e)
		if st.Size() != r.Bytes {
			t.Fatal("size")
		}
		m, e := ParseClassicCDF(f, st.Size(), 4096)
		must5293(t, e)
		if len(m.Variables) != 1 || m.Variables[0].Raw < 1<<32 {
			t.Fatal("nonvacuous width")
		}
		for _, q := range r.Queries {
			v := m.Variables[0]
			if v.Name != q.Variable {
				t.Fatal("variable")
			}
			off, n, e := v.PointExtent(m.Version, q.Point)
			must5293(t, e)
			if off > 1<<32 {
				beyond++
			}
			wire, e := ReadCDFPoint(f, st.Size(), m.Version, v, q.Point)
			must5293(t, e)
			if int64(len(wire)) != n || fmt.Sprintf("%x", sha256.Sum256(wire)) != q.WireSHA {
				t.Fatal("actual wide point")
			}
			t.Logf("%s logical=%d allocated=%d point=%v physical=%d bytes=%d", r.Name, r.Bytes, r.Allocated, q.Point, off, n)
		}
		must5293(t, f.Close())
	}
	if len(rows) != 2 || beyond < 2 {
		t.Fatal("wide controls")
	}
}
