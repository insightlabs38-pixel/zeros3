package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"time"
)

func main() {
	f, e := os.Open(os.Args[1])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	var n int
	var stats variantStats5077
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	start := time.Now()
	for sc.Scan() {
		var r struct {
			Source          string
			Path            []any
			Metadata, Value []byte
			Expected        any
			Stats           variantStats5077
		}
		if e := json.Unmarshal(sc.Bytes(), &r); e != nil {
			panic(e)
		}
		q, st, e := decode5077(r.Metadata, r.Value)
		if e != nil {
			panic(fmt.Sprintf("%s %v %v", r.Source, r.Path, e))
		}
		wire, e := json.Marshal(q)
		if e != nil {
			panic(e)
		}
		var y any
		if e = json.Unmarshal(wire, &y); e != nil {
			panic(e)
		}
		if !reflect.DeepEqual(y, r.Expected) || st != r.Stats {
			panic(fmt.Sprintf("different %s %v stats=%+v want=%+v", r.Source, r.Path, st, r.Stats))
		}
		n++
		stats.Nodes += st.Nodes
		stats.Depth = max(stats.Depth, st.Depth)
		stats.NonCanonical += st.NonCanonical
		stats.NonMonotonicArray += st.NonMonotonicArray
		stats.NonMonotonicObject += st.NonMonotonicObject
		stats.DuplicateDictionary += st.DuplicateDictionary
	}
	if e := sc.Err(); e != nil {
		panic(e)
	}
	runtime.ReadMemStats(&b)
	fmt.Printf("exact pairs=%d stats=%+v total_alloc=%d wall_ms=%.3f\n", n, stats, b.TotalAlloc-a.TotalAlloc, float64(time.Since(start).Microseconds())/1000)
	// Basic truncation and incorrect metadata version checks, not product exploit reproductions.
	for _, x := range []struct{ m, v []byte }{{[]byte{2, 0, 0}, []byte{0}}, {[]byte{1, 0, 0}, []byte{0x14, 42}}, {[]byte{1, 0, 0}, []byte{1, 1}}} {
		if _, _, e := decode5077(x.m, x.v); e == nil {
			panic("invalid reference accepted")
		}
	}
}
