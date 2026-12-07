package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma471Object(t testing.TB, src *repMem, f string) (id [32]byte, data []byte) {
	t.Helper()
	lib, name := filepath.Split(f)
	data, err := os.ReadFile(filepath.Join("testing-harnesses/z3", lib, "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	raw, _, _, err := repPQEncode(bytes.NewReader(data), int64(len(data)), repPQOptions{Limits: lim, Target: 32 << 10},
		func(_ string, id repPQID, data []byte) error {
			if src.put(data) != id {
				return fmt.Errorf("emitted component identity mismatch: %x", id)
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	full, err := repPQParseRecipe(raw, lim)
	if err != nil {
		t.Fatal(err)
	}
	o := &repObject{Kind: repKindParquet, Size: int64(len(data)), Recipe: raw[:len(raw)-len(full.Digests)*32]}
	for _, id := range full.Digests {
		n, err := src.Size(id)
		if err != nil {
			t.Fatal(err)
		}
		o.Members = append(o.Members, repMember{Role: repStored, SHA: id, Size: n})
	}
	return src.putRep(o), data
}

func ma471Check(t testing.TB, e *repEnv, id [32]byte, p []byte) error {
	t.Helper()
	c, err := e.open(id)
	if err != nil {
		return err
	}
	off := int64(len(p)) / 2
	k := min(int64(len(p))-off, 4096)
	got, _, err := repSCReadParquetRange(c, off, k)
	if err != nil || !bytes.Equal(got, p[off:off+k]) {
		return fmt.Errorf("expected exact native Parquet read: %v", err)
	}
	return nil
}

func TestMA471WideRecipeCache(t *testing.T) {
	src := newRepMem()
	env := src.env(repProdLimits)
	env.Cache = newRepReadCache(8 << 20)
	var ids [][32]byte
	var inputs [][]byte
	for i, n := range []int{16, 128, 1024} {
		id, p := ma471Object(t, src, fmt.Sprintf("parquetz3/wide-%d-i32.parquet", n))
		ids = append(ids, id)
		inputs = append(inputs, p)
		if e := ma471Check(t, env, id, p); e != nil {
			t.Fatal(e)
		}
		t.Run(fmt.Sprintf("owned-%d", n), func(t *testing.T) {
			cached, _ := env.Cache.getDerived(id).(*repPQRecipe)
			want := i > 0 && os.Getenv("MA471_CANDIDATE") == "1"
			if (cached != nil) != want {
				t.Fatalf("derived entry: %v for %d columns, want %v", cached != nil, n, want)
			}
			if cached != nil && (cached.borrowedMembers != nil || cached.digestCount() == 0) {
				t.Fatal("scoped entry does not own member identities")
			}
			if cached != nil {
				env.Cache.mu.Lock()
				cost := env.Cache.derived[id].cost
				env.Cache.mu.Unlock()
				if cost <= 0 || cost > 2<<20 {
					t.Fatalf("unbounded cached cost %d", cost)
				}
				t.Logf("owned recipe charge %d bytes", cost)
			}
		})
	}
	t.Run("small-cache-bypasses-entry", func(t *testing.T) {
		e := src.env(repProdLimits)
		e.Cache = newRepReadCache(128 << 10)
		if err := ma471Check(t, e, ids[2], inputs[2]); err != nil {
			t.Fatal(err)
		}
		if e.Cache.getDerived(ids[2]) != nil {
			t.Fatal("oversized derived recipe bypass failed")
		}
	})
	for i := 0; i < 4; i++ {
		t.Run(fmt.Sprintf("independent-reader-%d", i), func(t *testing.T) {
			t.Parallel()
			for _, j := range []int{2, 1, 0, 1, 2} {
				if e := ma471Check(t, env, ids[j], inputs[j]); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkMA471WideRecipeCache(b *testing.B) {
	for _, n := range []int{16, 128, 1024} {
		f := fmt.Sprintf("parquetz3/wide-%d-i32.parquet", n)
		b.Run(filepath.Base(f), func(b *testing.B) {
			src := newRepMem()
			id, p := ma471Object(b, src, f)
			for _, warm := range []bool{false, true} {
				b.Run(fmt.Sprintf("warm=%v", warm), func(b *testing.B) {
					env := src.env(repProdLimits)
					if warm {
						env.Cache = newRepReadCache(8 << 20)
					}
					c, e := env.open(id)
					if e != nil {
						b.Fatal(e)
					}
					off := int64(len(p)) / 2
					k := min(int64(len(p))-off, 4096)
					if _, e := repSCParquetRangeTo(c, io.Discard, off, k); e != nil {
						b.Fatal(e)
					}
					for b.Loop() {
						if _, e := repSCParquetRangeTo(c, io.Discard, off, k); e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		})
	}
}
