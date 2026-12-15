package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma3818Stream, ma3818Count bool
var ma3818Bytes int64
var ma3818Leaves int

type ma3818Read struct {
	*bytes.Reader
	calls, n int64
}

func (r *ma3818Read) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	r.n += int64(len(p))
	return r.Reader.ReadAt(p, o)
}
func TestMA3818GitRootStream(t *testing.T) {
	defer func() { ma3818Stream = false; ma3818Count = false }()
	dir := os.Getenv("MA3818_ASSETS")
	ids, e := os.ReadFile(filepath.Join(dir, "ids"))
	mustOK(t, e)
	want := strings.Fields(string(ids))
	for _, name := range []string{"default", "full", "ofs"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name+".pack")
			if name == "ofs" {
				path = os.Getenv("MA3818_OFS")
			}
			data, e := os.ReadFile(path)
			mustOK(t, e)
			get := func() (*repGTPack, *ma3818Read) {
				in := &ma3818Read{Reader: bytes.NewReader(data)}
				p, e := repGTParsePackAt(in, int64(len(data)), repGTSHA1, repGTLimits{})
				mustOK(t, e)
				in.n, in.calls = 0, 0
				return p, in
			}
			p, in := get()
			ma3818Stream = false
			base, e := p.Resolve()
			mustOK(t, e)
			n0, c0 := in.n, in.calls
			ro, rf := 0, 0
			for _, x := range p.Entries {
				if x.Kind == repGTofsDelta {
					ro++
				}
				if x.Kind == repGTrefDelta {
					rf++
				}
			}
			if name == "ofs" && (ro == 0 || rf != 0) || name == "default" && rf == 0 || name == "full" && (ro != 0 || rf != 0) {
				t.Fatalf("fixture variant missing: %d %d", ro, rf)
			}
			q, in := get()
			ma3818Stream, ma3818Count = true, true
			ma3818Leaves, ma3818Bytes = 0, 0
			got, e := q.Resolve()
			mustOK(t, e)
			ma3818Count = false
			if got != base || !reflect.DeepEqual(p.Entries, q.Entries) || in.n != n0 || in.calls != c0 {
				t.Fatal("resolver metadata or verified input work changed")
			}
			if name == "full" && ma3818Leaves != len(q.Entries) || name == "ofs" && ma3818Leaves == 0 {
				t.Fatal("streaming root opportunity missing")
			}
			out := make([]string, 0, len(q.Entries))
			for i, x := range q.Entries {
				out = append(out, hex.EncodeToString(x.ID))
				// Resolve still leaves every legitimate later Object call intact.
				b, e := q.Object(i, nil)
				mustOK(t, e)
				if !bytes.Equal(repGTObjectID(q.Algo, x.Type, b), x.ID) {
					t.Fatal("exact resolved object identity differs")
				}
			}
			slices.Sort(out)
			if !slices.Equal(want, out) {
				t.Fatal("native Git IDs changed")
			}
			t.Logf("MA3818 causal name=%s ofs=%d ref=%d leaves=%d streamed=%d verified_input=%d reads=%d", name, ro, rf, ma3818Leaves, ma3818Bytes, n0, c0)
			rounds := 7
			if testRace {
				rounds = 1
			}
			for j := range rounds {
				for _, mode := range []int{j % 2, 1 - j%2} {
					q, in := get()
					ma3818Stream = mode == 1
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					got, e := q.Resolve()
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					if e != nil || got != base || in.n != n0 || in.calls != c0 || !reflect.DeepEqual(p.Entries, q.Entries) {
						t.Fatalf("timed exactness: %v", e)
					}
					t.Logf("MA3818 price name=%s r=%d arm=%d ns=%d alloc=%d mallocs=%d", name, j, mode, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs)
				}
			}
			t.Logf("MA3818 exact: %s stats, decoded object IDs and verified read geometry unchanged", name)
		})
	}
}
