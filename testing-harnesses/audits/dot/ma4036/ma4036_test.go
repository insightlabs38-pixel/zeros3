package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMA4036ManagedFirstRun(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	repIXspoolMem = 1 << 20
	count := 50000
	for _, shape := range []string{"tiny", "zero", "duplicate", "wide"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			if shape == "tiny" {
				count = 96
			} else if shape == "wide" {
				count = 40
			} else {
				count = 50000
			}
			s, e := repIXNewSortedRefSpool(dir, count, 32<<20)
			mustOK(t, e)
			defer s.Close()
			dst, e := repIXNewRefSpool(dir, 32<<20)
			mustOK(t, e)
			defer dst.Close()
			type nested struct {
				pos, off    int64
				stream, cls byte
				v           string
			}
			v := make([]nested, count)
			spill := false
			for i := range v {
				x := nested{int64(i % 511), int64(i % 57), byte(i % 7), byte(i % 3), fmt.Sprintf("%06x+%s", i, strings.Repeat("q", 2))}
				if shape == "zero" {
					x.v = ""
				} else if shape == "wide" {
					x.v = strings.Repeat(x.v, 8300)
				}
				v[i] = x
				mustOK(t, s.Append(x.pos, x.off, x.stream, x.cls, []byte(x.v)))
				spill = spill || s.f != nil
			}
			if spill != (shape != "tiny") {
				t.Fatal("fixture spill state differs")
			}
			slices.SortStableFunc(v, func(a, b nested) int {
				if a.pos < b.pos {
					return -1
				}
				if a.pos > b.pos {
					return 1
				}
				if a.off < b.off {
					return -1
				}
				if a.off > b.off {
					return 1
				}
				return 0
			})
			mustOK(t, s.CopySorted(dst))
			mustOK(t, dst.Rewind())
			for i, x := range v {
				r, e := dst.Next()
				mustOK(t, e)
				if r.Pos != x.pos || r.Stream != x.stream || r.Class != x.cls || !bytes.Equal(r.Bytes, []byte(x.v)) {
					t.Fatalf("different sorted record %d", i)
				}
			}
			if _, e := dst.Next(); e != io.EOF {
				t.Fatalf("trailing sorted data: %v", e)
			}
			t.Logf("MA4036 exact: %s, %d stable records", shape, count)
		})
	}
}

func TestMA4036ManagedLifecycleBothBudgets(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	repIXspoolMem = 32 << 20
	t.Run("normal", TestDF111ManagedLifecycle)
	repIXspoolMem = 4096
	t.Run("forced-spill", TestDF111ManagedLifecycle)
}

func TestMA4036RoslynSpillInvariant(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4012_DATA"), "roslyn-4.13.0.dll"))
	mustOK(t, e)
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d" {
		t.Fatal("pinned CLR bytes differ")
	}
	repIXspoolMem = 32 << 20
	meta, cs := df111Components(t, raw)
	repIXspoolMem = 1 << 20
	other, ds := df111Components(t, raw)
	if len(cs) < 100 || !bytes.Equal(meta, other) || !slices.EqualFunc(cs, ds, bytes.Equal) {
		t.Fatal("CLR component sequence changes with spill pressure")
	}
	t.Logf("MA4036 exact: %d Roslyn components at both staging budgets", len(cs))
}
