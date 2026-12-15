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

func TestMA4038ManagedPackedRuns(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	repIXspoolMem = 320 << 10
	count := 50000
	for _, shape := range []string{"tiny", "zero", "duplicate", "wide"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			if shape == "tiny" {
				count = 96
			} else if shape == "wide" {
				count = 40
			} else {
				count = 80000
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
			if !spill {
				if s.runFile != nil || len(s.runs) != 0 {
					t.Fatal("no-spill created run file")
				}
			} else {
				if len(s.runs) < 2 || s.runFile == nil {
					t.Fatal("file-backed merge should have multiple sections")
				}
				var end int64
				for _, run := range s.runs {
					if run.off != end || run.n <= 0 {
						t.Fatal("run boundaries differ")
					}
					end += run.n
				}
				st, e := s.runFile.Stat()
				mustOK(t, e)
				if end != st.Size() {
					t.Fatal("tail not accounted")
				}
				entries, e := os.ReadDir(dir)
				mustOK(t, e)
				n := 0
				for _, x := range entries {
					if strings.HasPrefix(x.Name(), "zeros3-ref-run") {
						n++
					}
				}
				if n != 1 {
					t.Fatalf("expected exactly one packed run file, got %d", n)
				}
			}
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
			t.Logf("MA4038 exact: %s, %d stable records", shape, count)
		})
	}
}

func TestMA4038ManagedLifecycleBothBudgets(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	repIXspoolMem = 32 << 20
	t.Run("normal", TestDF111ManagedLifecycle)
	repIXspoolMem = 4096
	t.Run("forced-spill", TestDF111ManagedLifecycle)
}

func TestMA4038RoslynSpillInvariant(t *testing.T) {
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
	t.Logf("MA4038 exact: %d Roslyn components at both staging budgets", len(cs))
}

func TestMA4038ShortSection(t *testing.T) {
	old := repIXspoolMem
	repIXspoolMem = 4096
	defer func() { repIXspoolMem = old }()
	dir := t.TempDir()
	s, e := repIXNewSortedRefSpool(dir, 9000, 4<<20)
	mustOK(t, e)
	out, e := repIXNewRefSpool(dir, 4<<20)
	mustOK(t, e)
	for j := range 9000 {
		mustOK(t, s.Append(int64(j%31), int64(j%13), 1, 2, []byte(fmt.Sprintf("test-payload-%06d", j))))
	}
	if len(s.runs) < 2 {
		t.Fatal("test requires multiple sections")
	}
	s.runs[0].n--
	if e := s.CopySorted(out); e == nil {
		t.Fatal("short section accepted")
	}
	mustOK(t, s.Close())
	mustOK(t, out.Close())
	entries, e := os.ReadDir(dir)
	mustOK(t, e)
	if len(entries) != 0 {
		t.Fatal("files left after short section")
	}
}
