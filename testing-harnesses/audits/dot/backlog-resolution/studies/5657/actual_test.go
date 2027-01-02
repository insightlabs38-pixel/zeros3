package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

type rdfOrdinary5657 struct{ io.Reader }

func TestRDFBulkActual5657(t *testing.T) {
	mode := os.Getenv("ZS_RDF5657_MODE")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.RDFCreate("actual WordNet ntriples bulk")
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(os.Getenv("ZS_RDF5657_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var in io.Reader = f
	if mode == "stock" {
		in = rdfOrdinary5657{f}
	} else if mode != "candidate" {
		t.Fatal("mode")
	}
	runtime.GC()
	var b, a runtime.MemStats
	runtime.ReadMemStats(&b)
	st := time.Now()
	res, e := s.RDFLoad(t.Context(), r.ID, in, RDFLoadOptions{Format: "ntriples", Expect: r.Gen, Memory: 96 << 20})
	elapsed := time.Since(st).Nanoseconds()
	runtime.ReadMemStats(&a)
	if e != nil || !res.Committed || res.Terms != 169870 || res.Quads != 118337 || res.Inserted != 118337 {
		t.Fatal("actual RDF source", res, e)
	}
	ch, e := s.GraphCheck(res.Root.ID, res.Root.Gen)
	if e != nil || ch.Edges != 118337 || ch.Vertices != 169870 {
		t.Fatal("whole native graph proof", ch, e)
	}
	t.Logf("actual mode=%s digest=%x note=%q rows=%d terms=%d spilled=%d nativeNodeB=%d nativeChunkB=%d totalAlloc=%d elapsedNs=%d exact", mode, res.Root.Contents(), res.Root.Note, res.Quads, res.Terms, res.Spilled, res.NodeBytes, res.ChunkBytes, a.TotalAlloc-b.TotalAlloc, elapsed)
	if mode == "candidate" {
		if st, e := f.Stat(); e != nil || res.Spilled < st.Size() {
			t.Fatal("expected staged bytes", e, res.Spilled)
		}
	}
	fmt.Println("qualified actual native RDF")
}
