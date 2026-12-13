package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func ma2689Fixture(b testing.TB, n int, wide bool) (*Store, projectionScope) {
	b.Helper()
	st, e := OpenStore(b.TempDir())
	if e != nil {
		b.Fatal(e)
	}
	b.Cleanup(func() { st.Close() })
	ma2689OK(b, st.CreateBucket("b"))
	f, e := os.Open(os.Getenv("MA2689_CMAKE"))
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		b.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	for i := 0; i < n; {
		h, e := tr.Next()
		if e != nil {
			b.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 8192 {
			continue
		}
		raw, e := io.ReadAll(tr)
		if e != nil {
			b.Fatal(e)
		}
		var md map[string]string
		if wide && i%20 == 0 {
			md = map[string]string{"wide": strings.Repeat("metadata ", 300)}
		}
		_, e = st.PutObject("b", "scope/"+h.Name, raw, "application/octet-stream", md)
		ma2689OK(b, e)
		i++
	}
	// Scope matching must neither include a sibling prefix nor require stats.
	_, e = st.PutObject("b", "scope-sibling/excluded", []byte("excluded"), "text/plain", nil)
	ma2689OK(b, e)
	if wide {
		raw := bytes.Repeat([]byte("wide deterministic content lane\n"), 1<<18)
		_, e = st.PutObject("b", "scope/wide", raw, "application/octet-stream", nil)
		ma2689OK(b, e)
	}
	return st, projectionScope{bucket: "b", prefix: "scope", boundary: sha256.Sum256([]byte("MA2689 scope"))}
}

func ma2689Modes(s *Store) []struct {
	name string
	fn   func(projectionScope) (*projectionTree, error)
} {
	return []struct {
		name string
		fn   func(projectionScope) (*projectionTree, error)
	}{
		{"stock", s.ma2695OldBuildProjection}, {"scratch", s.ma2689Scratch}, {"typed", s.ma2689Typed}, {"meta", s.ma2689Meta}, {"combined", s.buildProjection},
	}
}

func TestMA2689ProjectionColdBuildExact(t *testing.T) {
	for _, n := range []int{144, 4250} {
		s, scope := ma2689Fixture(t, n, n > 144)
		tests := ma2689Modes(s)
		want, e := tests[0].fn(scope)
		if e != nil {
			t.Fatal(e)
		}
		if want.rows != n && want.rows != n+1 {
			t.Fatal(want.rows, n)
		}
		for _, v := range tests[1:] {
			got, e := v.fn(scope)
			if e != nil || got.root() != want.root() || !reflect.DeepEqual(got.leaves, want.leaves) {
				t.Fatal(n, v.name, e)
			}
		}
		scope.bucket = "missing"
		for _, v := range tests {
			if _, err := v.fn(scope); err != errNoSuchBucket {
				t.Fatal(v.name, err)
			}
		}
		t.Logf("MA2689 %d rows exact all four cold build variants", want.rows)
	}
}

var ma2689Tree *projectionTree

func BenchmarkMA2689ProjectionColdBuild(b *testing.B) {
	for _, lane := range []struct {
		name string
		n    int
		wide bool
	}{{"sparse-files", 144, false}, {"sparse-mixed", 1400, true}, {"dense-mixed", 4250, true}} {
		s, scope := ma2689Fixture(b, lane.n, lane.wide)
		for _, v := range ma2689Modes(s) {
			b.Run(fmt.Sprintf("%s/%s", lane.name, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					out, e := v.fn(scope)
					if e != nil {
						b.Fatal(e)
					}
					ma2689Tree = out
				}
			})
		}
	}
}

func ma2689OK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
