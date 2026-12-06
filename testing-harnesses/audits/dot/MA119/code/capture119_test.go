package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var hook119Class func(*repCLSlot)
var hook119RVA func(int64)
var hook119Check func([]repCLRegion, []repCLSlot)
var hook119Tables func([]repCLSlot)
var hook119Aliases func([]byte, []repCLSlot)

type trace119 struct {
	File               string
	SHA                [32]byte
	Strings            []byte
	Aliases, Validated []repCLSlot
	TablePrefix        int
	TableLo, TableHi   int64
	Headers            []repCLRegion
	Classes            []repCLSlot
	RVAs               []int64
}

func save119(t testing.TB, path string, x *trace119) {
	t.Helper()
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	w := bufio.NewWriter(f)
	e = gob.NewEncoder(w).Encode(x)
	if e2 := w.Flush(); e == nil {
		e = e2
	}
	if e2 := f.Close(); e == nil {
		e = e2
	}
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA119Capture(t *testing.T) {
	out := os.Getenv("MA119_OUT")
	if out == "" {
		t.Skip("set MA119_OUT")
	}
	if e := os.Mkdir(out, 0700); e != nil {
		t.Fatal(e)
	}
	for _, a := range assets116(t) {
		x := trace119{File: a.name, SHA: sha256.Sum256(a.buf), TablePrefix: -1}
		var parts [][]byte
		hook119Tables = func(q []repCLSlot) {
			x.TablePrefix = len(q)
			if len(q) > 0 {
				x.TableLo, x.TableHi = q[0].Off, q[len(q)-1].Off
				for i := 1; i < len(q); i++ {
					if q[i].Off < q[i-1].Off {
						t.Fatal(a.name, "table slots not in file order")
					}
				}
			}
		}
		hook119Aliases = func(b []byte, s []repCLSlot) { x.Strings = bytes.Clone(b); x.Aliases = append([]repCLSlot(nil), s...) }
		hook119Check = func(g []repCLRegion, s []repCLSlot) {
			x.Headers = append([]repCLRegion(nil), g...)
			x.Validated = append([]repCLSlot(nil), s...)
		}
		hook119Class = func(s *repCLSlot) { x.Classes = append(x.Classes, *s) }
		hook119RVA = func(o int64) { x.RVAs = append(x.RVAs, o) }
		r, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil },
		})
		hook119Aliases, hook119Check, hook119Class, hook119Tables = nil, nil, nil, nil
		if e != nil {
			t.Fatal(a.name, e)
		}
		restored, e := repCLDecode(r.Meta, parts)
		hook119RVA = nil
		if e != nil || !bytes.Equal(restored, a.buf) {
			t.Fatal(a.name, "exact roundtrip", e)
		}
		if x.TablePrefix < 0 || x.TablePrefix > len(x.Aliases) || len(x.Validated) == 0 {
			t.Fatal(a.name, "could not capture actual ranges")
		}
		refs, interior, tail, zeros := 0, 0, 0, 0
		seen := map[uint32]bool{}
		for i, s := range x.Aliases {
			if s.Sp != repCLSpStr {
				continue
			}
			refs++
			if i >= x.TablePrefix {
				tail++
			}
			if s.Off < x.TableLo || s.Off > x.TableHi {
				t.Fatal(a.name, "String slot outside table extent")
			}
			if s.Val == 0 {
				zeros++
			} else if int(s.Val) >= len(x.Strings) {
				t.Fatal("invalid observed offset")
			} else if x.Strings[s.Val-1] != 0 {
				interior++
				seen[s.Val] = true
			}
		}

		stat := [repCLNumClasses]int{}
		for _, s := range x.Classes {
			stat[repCLslotClass(&s)]++
		}
		expected := r.Stats.Slots
		expected[repCLClsLayout] = 0 // layout is emitted directly, not through this classifier
		if stat != expected {
			t.Fatal(a.name, "classification exposures differ", stat, r.Stats.Slots)
		}
		save119(t, filepath.Join(out, a.name+".gob"), &x)
		t.Logf("CAP119\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\t%v", a.name, len(x.Strings), len(x.Aliases), x.TablePrefix, len(x.Classes), len(x.RVAs), len(x.Headers), refs, interior, len(seen), zeros, tail, x.SHA, stat)
	}
}
