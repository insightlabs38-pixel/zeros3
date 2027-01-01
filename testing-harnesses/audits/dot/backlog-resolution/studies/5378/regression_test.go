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

type mixedCase5378 struct {
	File, Var, Storage, Status, Target string
	Shape                              []int64
	RawSHA                             string `json:"raw_sha"`
	MaskSHA                            string `json:"mask_sha"`
	ValidSHA                           string `json:"valid_sha"`
	Valid                              int64
}

func code5378(s string) uint32 {
	switch s {
	case "i1":
		return 1
	case "i2":
		return 3
	case "i4":
		return 4
	case "i8":
		return 10
	case "u1":
		return 7
	case "u2":
		return 8
	case "u4":
		return 9
	case "u8":
		return 11
	case "f4":
		return 5
	case "f8":
		return 6
	}
	return 0
}
func TestCDFPromotedPacking5378(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(root, "studies/5377/out/profile.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []mixedCase5378
	if e = json.Unmarshal(b, &cases); e != nil || len(cases) != 2420 {
		t.Fatal("actual oracle", e)
	}
	type source struct {
		f        *os.File
		size     int64
		metadata CDFMetadata
	}
	sources := map[string]source{}
	defer func() {
		for _, s := range sources {
			s.f.Close()
		}
	}()
	var ok, refused int
	var values int64
	for _, c := range cases {
		s, found := sources[c.File]
		if !found {
			p := filepath.Join("/tmp/zs-netcdf5292-originals", c.File)
			if c.File == "lattice.nc" {
				p = "/tmp/zs-cdf5361/lattice.nc"
			}
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			stat, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			md, e := ParseClassicCDF(f, stat.Size(), 32<<20)
			if e != nil {
				t.Fatal(e)
			}
			s = source{f, stat.Size(), md}
			sources[c.File] = s
		}
		var v CDFVariable
		found = false
		for _, x := range s.metadata.Variables {
			if x.Name == c.Var {
				v = x
				found = true
				break
			}
		}
		if !found || v.Type != code5378(c.Storage) {
			t.Fatal("actual variable identity", c.File, c.Var, v.Type)
		}
		lo := make([]int64, len(v.Shape))
		h := sha256.New()
		if e := CDFReadWindow(ctx, s.f, s.size, s.metadata.Version, v, lo, v.Shape, 0, func(p []byte) error { h.Write(p); return nil }); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != c.RawSHA {
			t.Fatal("raw identity", c.Var, e)
		}
		p, e := NewCDFNumericPlan(v, CDFNumericOptions{Packing: "netcdf4-float"})
		if c.Status != "ok" {
			if e == nil {
				t.Fatal("expected explicit refusal", c.Var, c.Status)
			}
			refused++
			continue
		}
		if e != nil || p.OutputType() != code5378(c.Target) {
			t.Fatal("promoted plan", c.File, c.Var, c.Target, p.OutputType(), e)
		}
		mask, valid := sha256.New(), sha256.New()
		var count int64
		e = CDFReadNumericWindow(ctx, s.f, s.size, s.metadata.Version, v, lo, v.Shape, 0, CDFNumericOptions{Packing: "netcdf4-float"}, func(x CDFNumericChunk) error {
			w := cdfNumericSize(x.Type)
			if x.Type != code5378(c.Target) || len(x.Values) != w*len(x.Missing) {
				return fmt.Errorf("projection geometry")
			}
			mask.Write(x.Missing)
			for i, m := range x.Missing {
				if m == 0 {
					count++
					valid.Write(x.Values[i*w : (i+1)*w])
				}
			}
			return nil
		})
		if e != nil || count != c.Valid || fmt.Sprintf("%x", mask.Sum(nil)) != c.MaskSHA || fmt.Sprintf("%x", valid.Sum(nil)) != c.ValidSHA {
			t.Fatalf("%s %s expected valid%d mask%s data%s actual%d %x %x error%v", c.File, c.Var, c.Valid, c.MaskSHA, c.ValidSHA, count, mask.Sum(nil), valid.Sum(nil), e)
		}
		ok++
		values += count
	}
	if ok != 782 || refused != 1638 || values != 3876456 {
		t.Fatal("coverage", ok, refused, values)
	}
	if _, e := NewCDFNumericPlan(CDFVariable{Type: 3}, CDFNumericOptions{Packing: "unknown"}); e == nil {
		t.Fatal("unknown profile")
	}
	// The compatibility policy must not change the prior default, explicit
	// fill values, or stored-domain validity bounds for unsigned bytes.
	for _, tc := range []struct {
		packing string
		attrs   []CDFAttribute
		want    byte
	}{
		{"", nil, 1}, {"netcdf4-float", nil, 0},
		{"netcdf4-float", []CDFAttribute{{Name: "_FillValue", Type: 7, Count: 1, Raw: []byte{255}}}, 1},
		{"netcdf4-float", []CDFAttribute{{Name: "valid_max", Type: 7, Count: 1, Raw: []byte{254}}}, 1},
	} {
		plan, e := NewCDFNumericPlan(CDFVariable{Type: 7, Attrs: tc.attrs}, CDFNumericOptions{Packing: tc.packing})
		if e != nil {
			t.Fatal(e)
		}
		_, mask, e := plan.Decode([]byte{254, 255}, 0)
		if e != nil || len(mask) != 2 || mask[0] != 0 || mask[1] != tc.want {
			t.Fatal("unsigned byte fill policy", tc, mask, e)
		}
	}
	t.Logf("actual admitted %d refused %d exact valid%d", ok, refused, values)
}
