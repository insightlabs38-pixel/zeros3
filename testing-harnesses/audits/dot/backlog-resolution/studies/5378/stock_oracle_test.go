package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type semantic5354 struct {
	Status, Dtype string
	Mask          []int
	ValidHex      string `json:"valid_hex"`
	MaskSHA       string `json:"mask_sha"`
	ValidSHA      string `json:"valid_sha"`
}
type cdfCase5354 struct {
	File, Var, Dtype string
	Shape            []int64
	N                int
	Sample           []int64
	RawHex           string `json:"raw_hex"`
	RawSHA           string `json:"raw_sha"`
	ActualMaskSHA    string `json:"actual_mask_sha"`
	ActualValidSHA   string `json:"actual_valid_sha"`
	Strict, Compat   semantic5354
}

func dtype5354(s string) uint32 {
	if len(s) < 2 {
		return 0
	}
	switch s[len(s)-2:] {
	case "i1":
		return 1
	case "i2":
		return 3
	case "i4":
		return 4
	case "f4":
		return 5
	case "f8":
		return 6
	case "u1":
		return 7
	case "u2":
		return 8
	case "u4":
		return 9
	case "i8":
		return 10
	case "u8":
		return 11
	}
	return 0
}
func point5354(n int64, shape []int64) []int64 {
	x := make([]int64, len(shape))
	for i := len(shape) - 1; i >= 0; i-- {
		x[i], n = n%shape[i], n/shape[i]
	}
	return x
}
func TestClassicNumericNative5354(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(root, "studies/5346/out/oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []cdfCase5354
	if e = json.Unmarshal(b, &cases); e != nil {
		t.Fatal(e)
	}
	if len(cases) != 107 {
		t.Fatal("oracle count")
	}
	strictN, compatN, rejects := 0, 0, 0
	var nvalues int64
	sampleCount := 0
	for _, c := range cases {
		p := filepath.Join("/tmp/zs-netcdf5292-originals", c.File)
		if _, e = os.Stat(p); os.IsNotExist(e) {
			p = filepath.Join("/tmp/zs-cdf5346", c.File)
		}
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		m, e := ParseClassicCDF(f, st.Size(), 32<<20)
		if e != nil {
			t.Fatal(c.File, e)
		}
		var v CDFVariable
		found := false
		for _, x := range m.Variables {
			if x.Name == c.Var {
				v = x
				found = true
				break
			}
		}
		if !found || v.Type != dtype5354(c.Dtype) {
			t.Fatal("source field", c.File, c.Var, v.Type)
		}
		if len(v.Shape) != len(c.Shape) {
			t.Fatal("rank")
		}
		for i, n := range v.Shape {
			if n != c.Shape[i] {
				t.Fatal("shape")
			}
		}
		var raw []byte
		for _, i := range c.Sample {
			a, e := ReadCDFPoint(f, st.Size(), m.Version, v, point5354(i, v.Shape))
			if e != nil {
				t.Fatal("raw sample", c.File, c.Var, i, e)
			}
			raw = append(raw, a...)
		}
		want, e := hex.DecodeString(c.RawHex)
		if e != nil || !bytes.Equal(raw, want) {
			t.Fatal("sample raw identity", c.File, c.Var, e)
		}
		sampleCount += len(c.Sample)
		for _, mode := range []bool{false, true} {
			oracle := c.Strict
			if mode {
				oracle = c.Compat
			}
			options := CDFNumericOptions{StrictAttributeTypes: !mode}
			plan, e := NewCDFNumericPlan(v, options)
			if oracle.Status != "ok" {
				if e == nil {
					t.Fatal("invalid admitted", c.File, c.Var, oracle.Status)
				}
				countRead := &counter5354{r: f}
				lo := make([]int64, len(v.Shape))
				hi := append([]int64(nil), v.Shape...)
				called := false
				if e = CDFReadNumericWindow(ctx, countRead, st.Size(), m.Version, v, lo, hi, 0, options, func(CDFNumericChunk) error { called = true; return nil }); e == nil || called || countRead.calls != 0 {
					t.Fatal("invalid semantic read", c.Var, e)
				}
				rejects++
				continue
			}
			if e != nil || plan.OutputType() != dtype5354(oracle.Dtype) {
				t.Fatal("plan", c.File, c.Var, mode, e, plan.OutputType(), oracle.Dtype)
			}
			data, mask, e := plan.Decode(raw, 0)
			if e != nil || len(mask) != len(oracle.Mask) {
				t.Fatal("sample decode", e)
			}
			var valid []byte
			ow := cdfNumericSize(plan.OutputType())
			for i, x := range mask {
				if int(x) != oracle.Mask[i] {
					t.Fatal("sample mask", c.File, c.Var, mode, i, x, oracle.Mask[i])
				}
				if x == 0 {
					valid = append(valid, data[i*ow:(i+1)*ow]...)
				} else {
					if !bytes.Equal(data[i*ow:(i+1)*ow], make([]byte, ow)) {
						t.Fatal("masked bytes leaked")
					}
				}
			}
			if fmt.Sprintf("%x", valid) != oracle.ValidHex {
				t.Fatal("sample semantic bytes", c.File, c.Var, mode, fmt.Sprintf("%x", valid), oracle.ValidHex)
			}
			hraw, hm, hv := sha256.New(), sha256.New(), sha256.New()
			count := int64(0)
			lo := make([]int64, len(v.Shape))
			hi := append([]int64(nil), v.Shape...)
			if e = CDFReadWindow(ctx, f, st.Size(), m.Version, v, lo, hi, 0, func(b []byte) error { hraw.Write(b); return nil }); e != nil {
				t.Fatal("raw full", e)
			}
			if e = CDFReadNumericWindow(ctx, f, st.Size(), m.Version, v, lo, hi, 0, options, func(c CDFNumericChunk) error {
				if c.Type != plan.OutputType() || len(c.Values) != len(c.Missing)*ow || len(c.Values)+len(c.Missing) > 1<<20 {
					return fmt.Errorf("bounded typed chunk")
				}
				hm.Write(c.Missing)
				count += int64(len(c.Missing))
				for i, x := range c.Missing {
					if x == 0 {
						hv.Write(c.Values[i*ow : (i+1)*ow])
					} else if !bytes.Equal(c.Values[i*ow:(i+1)*ow], make([]byte, ow)) {
						return fmt.Errorf("masked bytes")
					}
				}
				return nil
			}); e != nil || count != int64(c.N) {
				t.Fatal("complete numeric stream", c.File, c.Var, count, e)
			}

			if got := fmt.Sprintf("%x", hraw.Sum(nil)); got != c.RawSHA {
				t.Fatal("full raw SHA", c.File, c.Var, got, c.RawSHA)
			}
			gmask, gvalid := fmt.Sprintf("%x", hm.Sum(nil)), fmt.Sprintf("%x", hv.Sum(nil))
			if gmask != oracle.MaskSHA || gvalid != oracle.ValidSHA || gmask != c.ActualMaskSHA || gvalid != c.ActualValidSHA {
				t.Fatal("complete semantic oracle", c.File, c.Var, mode, gmask, gvalid, oracle.MaskSHA, oracle.ValidSHA)
			}
			nvalues += count
			if mode {
				compatN++
			} else {
				strictN++
			}
		}
		f.Close()
	}
	if strictN != 88 || compatN != 97 || rejects != 29 || sampleCount != 3097 {
		t.Fatal("coverage", strictN, compatN, rejects, sampleCount)
	}
	t.Logf("actual source vars%d samples%d strict%d compatible%d refused plans%d complete admitted values checked%d", len(cases), sampleCount, strictN, compatN, rejects, nvalues)
}

type counter5354 struct {
	r     io.ReaderAt
	calls int
}

func (c *counter5354) ReadAt(b []byte, off int64) (int, error) { c.calls++; return c.r.ReadAt(b, off) }
func TestClassicNumericPinBudget5354(t *testing.T) {
	ctx := context.Background()
	p := "/tmp/zs-cdf5346/NETCDF3_64BIT_DATA.nc"
	raw, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	dir, db := t.TempDir(), t.TempDir()
	if e = os.WriteFile(filepath.Join(dir, "d.nc"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(db)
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
	if _, e = w.SyncDir(dir, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenClassicCDF(ctx, root.Tree, root.Gen, "d.nc", 0)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if r.Info().TreeCommitment != fmt.Sprintf("%x", root.commit) {
		t.Fatal("pin")
	}
	var data, mask []byte
	read := func(c CDFNumericChunk) error {
		if c.Type != 5 {
			return fmt.Errorf("typed out")
		}
		data = append(data, c.Values...)
		mask = append(mask, c.Missing...)
		return nil
	}
	if e = r.ReadNumericWindow(ctx, "short", []int64{0}, []int64{16}, 80, CDFNumericOptions{}, read); e != nil || len(data) != 64 || len(mask) != 16 {
		t.Fatal("native numeric", e, len(data), len(mask))
	}
	first, firstMask := bytes.Clone(data), bytes.Clone(mask)
	data, mask = nil, nil
	if e = r.ReadNumericWindow(ctx, "short", []int64{0}, []int64{16}, 79, CDFNumericOptions{}, read); e == nil || len(data) != 0 {
		t.Fatal("budget refusal", e)
	}
	if e = r.ReadNumericWindow(ctx, "short", []int64{2}, []int64{2}, 1, CDFNumericOptions{}, read); e != nil || len(data) != 0 {
		t.Fatal("empty selection", e)
	}
	cancel, stop := context.WithCancel(ctx)
	stop()
	if e = r.ReadNumericWindow(cancel, "short", []int64{0}, []int64{1}, 0, CDFNumericOptions{}, read); e == nil {
		t.Fatal("cancel")
	}
	marker := errors.New("callback refused")
	if e = r.ReadNumericWindow(ctx, "short", []int64{0}, []int64{1}, 0, CDFNumericOptions{}, func(CDFNumericChunk) error { return marker }); !errors.Is(e, marker) {
		t.Fatal("callback", e)
	}
	// Remove from current head; the pinned generation's verified numeric view still returns the same bytes.
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove("d.nc"); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if x, e := s.FileTreeOpenClassicCDF(ctx, head.Tree, head.Gen, "d.nc", 0); e == nil {
		x.Close()
		t.Fatal("removed source still opens")
	}
	data, mask = nil, nil
	if e = r.ReadNumericWindow(ctx, "short", []int64{0}, []int64{16}, 80, CDFNumericOptions{}, read); e != nil || !bytes.Equal(data, first) || !bytes.Equal(mask, firstMask) {
		t.Fatal("old pin exact", e)
	}
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	if e = r.ReadNumericWindow(ctx, "short", []int64{0}, []int64{1}, 0, CDFNumericOptions{}, read); e == nil {
		t.Fatal("closed view")
	}
}
