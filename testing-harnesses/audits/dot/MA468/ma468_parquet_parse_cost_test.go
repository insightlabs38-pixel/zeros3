package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma468Setup(t testing.TB, f string) ([]byte, *repCall, *repPQRecipe, repPQGetter, repPQLimits) {
	t.Helper()
	data, raw, full, get, lim := ma465Build(t, f)
	ids := full.Digests
	pre := len(raw) - 32*len(ids)
	if pre <= 0 || len(ids) == 0 {
		t.Fatal("missing recipe member suffix")
	}
	members := make([]repMember, len(ids))
	for k, id := range ids {
		if !bytes.Equal(raw[pre+k*32:pre+(k+1)*32], id[:]) {
			t.Fatal("noncanonical recipe split")
		}
		c, e := get(id)
		if e != nil {
			t.Fatal(e)
		}
		members[k] = repMember{Role: repStored, SHA: id, Size: int64(len(c))}
	}
	call := &repCall{Rep: &repObject{Kind: repKindParquet, Size: int64(len(data)), Recipe: raw[:pre], Members: members}}
	parsed, e := repSCparquetReadRecipe(call)
	if e != nil || parsed.borrowedMembers == nil {
		t.Fatalf("canonical split parser: %v", e)
	}
	return data, call, parsed, get, lim
}

func TestMA468ParseCost(t *testing.T) {
	t.Run("admission-control", TestMA468WideAdmissionControl)
	for _, f := range append(append([]string(nil), ma465Files...), "parquetz3/pa_rg500.parquet", "parquetz3/wide-16-i32.parquet", "parquetz3/wide-128-i32.parquet", "parquetz3/wide-1024-i32.parquet") {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, call, parsed, get, lim := ma468Setup(t, f)
			for _, off := range []int64{0, int64(len(data)) / 3, int64(len(data)) / 2, int64(len(data)) - 4096} {
				if off < 0 {
					continue
				}
				a, n := off, min(int64(len(data))-off, 4096)
				for _, rec := range []*repPQRecipe{parsed, nil} {
					if rec == nil {
						var e error
						rec, e = repSCparquetReadRecipe(call)
						if e != nil {
							t.Fatal(e)
						}
					}
					var out bytes.Buffer
					_, e := repPQdecodeRange(&out, rec, get, a, n, lim)
					if e != nil || !bytes.Equal(out.Bytes(), data[a:a+n]) {
						t.Fatalf("range %d+%d: %v", a, n, e)
					}
				}
			}
			t.Logf("recipe_B=%d members=%d cols=%d segments=%d", len(call.Rep.Recipe), len(call.Rep.Members), len(parsed.Cols), len(parsed.Segs))
		})
	}
}

func TestMA468WideAdmissionControl(t *testing.T) {
	p, err := os.ReadFile("testing-harnesses/z3/parquetz3/testdata/wide-2048-i32.parquet")
	if err != nil {
		t.Fatal(err)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	_, _, _, err = repPQEncode(bytes.NewReader(p), int64(len(p)), repPQOptions{Limits: lim}, func(string, repPQID, []byte) error { return nil })
	if !errors.Is(err, repPQErrLimit) {
		t.Fatalf("2048-column structured transform should keep the registered limit: %v", err)
	}
	l := newAuthLab(t)
	l.put("wide.parquet", p)
	l.exact("over structured column limit")
	t.Logf("plain store preserves %d bytes; structured column limit %d", len(p), lim.MaxColumns)
}

var ma468Keep *repPQRecipe

func BenchmarkMA468ParseCost(b *testing.B) {
	for _, f := range append(append([]string(nil), ma465Files...), "parquetz3/pa_rg500.parquet", "parquetz3/wide-16-i32.parquet", "parquetz3/wide-128-i32.parquet", "parquetz3/wide-1024-i32.parquet") {
		b.Run(filepath.Base(f), func(b *testing.B) {
			b.Setenv("ZEROS3_PQ_WORKERS", "1")
			data, c, r, get, lim := ma468Setup(b, f)
			a := int64(len(data)) / 2
			n := min(int64(len(data))-a, 4096)
			b.Run("parse-only", func(b *testing.B) {
				for b.Loop() {
					q, e := repSCparquetReadRecipe(c)
					if e != nil {
						b.Fatal(e)
					}
					ma468Keep = q
				}
			})
			b.Run("parse-and-range", func(b *testing.B) {
				for b.Loop() {
					q, e := repSCparquetReadRecipe(c)
					if e != nil {
						b.Fatal(e)
					}
					if _, e = repPQdecodeRange(io.Discard, q, get, a, n, lim); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run("already-parsed", func(b *testing.B) {
				for b.Loop() {
					if _, e := repPQdecodeRange(io.Discard, r, get, a, n, lim); e != nil {
						b.Fatal(e)
					}
				}
			})
		})
	}
}
