package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func padded5657(t *testing.T, p, body string) {
	t.Helper()
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	block := "# " + strings.Repeat("x", 4092) + "\n"
	for i := 0; i < 2200; i++ {
		if _, e = f.WriteString(block); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = f.WriteString(body); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}
func load5657(t *testing.T, s *Store, r *RecordsRoot, p string, mode bool, o RDFLoadOptions) (*RDFResult, error) {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var in io.Reader = f
	if !mode {
		in = rdfOrdinary5657{f}
	}
	o.Expect = r.Gen
	return s.RDFLoad(t.Context(), r.ID, in, o)
}
func TestRDFBulkControls5657(t *testing.T) {
	dir := t.TempDir()
	simple := filepath.Join(dir, "simple.nt")
	named := filepath.Join(dir, "named.nq")
	bad := filepath.Join(dir, "bad.nt")
	huge := filepath.Join(dir, "huge.nt")
	body := "_:b <urn:p> \"hello\"@en .\n_:b <urn:p> \"hello\"@en .\n<urn:s> <urn:p> _:b .\n<urn:s> <urn:p2> <urn:s> .\n"
	padded5657(t, simple, body)
	padded5657(t, named, "_:b <urn:p> <urn:o> _:g .\n<urn:s> <urn:p> _:b <urn:g> .\n")
	padded5657(t, bad, body+"not a triple\n")
	padded5657(t, huge, body+"<urn:s> <urn:p> \""+strings.Repeat("v", 3<<20)+"\" .\n")
	cases := []struct {
		name, file string
		o          RDFLoadOptions
		prior      bool
		fail       bool
		bulk       bool
	}{{"fresh", simple, RDFLoadOptions{Format: "ntriples", Memory: 96 << 20}, false, false, true}, {"scope", simple, RDFLoadOptions{Format: "ntriples", Scope: "shared", Memory: 96 << 20}, false, false, false}, {"existing", simple, RDFLoadOptions{Format: "ntriples", Memory: 96 << 20}, true, false, false}, {"named", named, RDFLoadOptions{Format: "nquads", Memory: 96 << 20}, false, false, false}, {"skip", bad, RDFLoadOptions{Format: "ntriples", Skip: true, Memory: 96 << 20}, false, false, false}, {"malformed", bad, RDFLoadOptions{Format: "ntriples", Memory: 96 << 20}, false, true, false}, {"lowBudget", simple, RDFLoadOptions{Format: "ntriples", Memory: 8 << 20}, false, false, false}, {"largeTermFallback", huge, RDFLoadOptions{Format: "ntriples", Memory: 96 << 20}, false, false, true}}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			var expected [32]byte
			var note string
			var expectedCounts [4]int64
			for _, mode := range []bool{false, true} {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				r, e := s.RDFCreate("control")
				if e != nil {
					t.Fatal(e)
				}
				if c.prior {
					x, e := s.RDFLoad(t.Context(), r.ID, strings.NewReader("<urn:old> <urn:p> <urn:o> .\n"), RDFLoadOptions{Format: "ntriples", Expect: r.Gen})
					if e != nil {
						t.Fatal(e)
					}
					r = x.Root
				}
				st := r
				v, e := load5657(t, s, r, c.file, mode, c.o)
				if c.fail {
					if e == nil {
						t.Fatal("invalid source accepted")
					}
					r2, e := s.RecordsOpen(r.ID, 0)
					if e != nil || r2.Root().Commitment() != st.Commitment() {
						t.Fatal("failure altered head", e)
					}
					r2.Close()
				} else {
					if e != nil || !v.Committed {
						t.Fatal(c.name, mode, e, v)
					}
					r = v.Root
					counts := [4]int64{v.Terms, v.Inserted, v.Present, v.Skipped}
					if !mode {
						expected, note, expectedCounts = r.Contents(), r.Note, counts
					} else if r.Contents() != expected || r.Note != note || counts != expectedCounts {
						t.Fatal("stock and candidate exact identity", mode, counts, expectedCounts)
					}
					if mode && c.bulk && v.Spilled == 0 {
						t.Fatal("bulk stage not exercised")
					}
					p, e := s.GraphCheck(r.ID, r.Gen)
					if e != nil || p.Edges != v.Quads {
						t.Fatal("whole proof", e)
					}
				}
				left, e := filepath.Glob(filepath.Join(s.root, "tmp", "rdf-terms-*"))
				if e != nil || len(left) != 0 {
					t.Fatal("leaked scratch", left, e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
	// Parallel independent live loads exercise per-load rather than global selection state.
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	a, e := s.RDFCreate("concurrent")
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.RDFCreate("concurrent")
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	dig := [2][32]byte{}
	errs := make([]error, 2)
	for i, r := range []*RecordsRoot{a, b} {
		wg.Add(1)
		go func(i int, r *RecordsRoot) {
			defer wg.Done()
			f, e := os.Open(simple)
			if e != nil {
				errs[i] = e
				return
			}
			defer f.Close()
			v, e := s.RDFLoad(context.Background(), r.ID, f, RDFLoadOptions{Format: "ntriples", Expect: r.Gen, Memory: 96 << 20})
			if e != nil {
				errs[i] = e
				return
			}
			dig[i] = v.Root.Contents()
		}(i, r)
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || dig[0] != dig[1] {
		t.Fatal("concurrent source identities", errs)
	}
}

type cancelReader5657 struct {
	r      *bytes.Reader
	cancel context.CancelFunc
}

func (r *cancelReader5657) Read(b []byte) (int, error) { n, e := r.r.Read(b); r.cancel(); return n, e }
func TestRDFBulkCancellation5657(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	m, e := bagMemory(ctx, 64<<20, dir, 1<<30)
	if e != nil {
		t.Fatal(e)
	}
	defer m.close()
	r, e := NewRDFReader(&cancelReader5657{bytes.NewReader([]byte("<urn:s> <urn:p> <urn:o> .\n")), cancel}, "ntriples")
	if e != nil {
		t.Fatal(e)
	}
	p, e := rdfBulkPrepare(ctx, r, m)
	if p != nil {
		p.close()
	}
	if e == nil {
		t.Fatal("cancel accepted")
	}
	l, e := filepath.Glob(filepath.Join(dir, "rdf-terms-*"))
	if e != nil || len(l) != 0 {
		t.Fatal("cancellation scratch", fmt.Sprint(l), e)
	}
}
