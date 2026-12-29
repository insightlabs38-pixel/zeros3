package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeBF16FPE3636(t *testing.T) {
	dir := "/workspace/scratch/59970b1bf780/zs-lr51-3635"
	file, e := os.Open(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	csvr := csv.NewReader(file)
	csvr.Comma = '\t'
	rows, e := csvr.ReadAll()
	if e != nil || len(rows) != 24 {
		t.Fatal(e, len(rows))
	}
	type profile struct {
		Name string
		data []byte
		dt   ncNumcoreDType
	}
	var p []profile
	for _, x := range rows[1:] {
		b, e := os.ReadFile(filepath.Join(dir, x[0]+".bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x[10] {
			t.Fatal("pinned BF16", x[0], e)
		}
		p = append(p, profile{x[0], b, ncNumcoreDBF16})
	}
	// Exhaustive bit patterns and short/odd lengths; non-BF16 lanes must remain
	// byte-identical, explicitly synthetic controls rather than model data.
	all := make([]byte, 65536*2)
	for i := 0; i < 65536; i++ {
		binary.LittleEndian.PutUint16(all[2*i:], uint16(i))
	}
	p = append(p, profile{"all-BF16-bits", all, ncNumcoreDBF16})
	for _, n := range []int{1, 2, 3, 17, 1025} {
		p = append(p, profile{fmt.Sprint("short-", n), all[:n*2], ncNumcoreDBF16})
	}
	p = append(p, profile{"synthetic-F16-control", all, ncNumcoreDF16}, profile{"synthetic-F32-control", all, ncNumcoreDF32})
	for _, x := range p {
		for _, cap := range []int{8192, 65536, 262144} {
			for off := 0; off < len(x.data); off += cap {
				raw := x.data[off:min(len(x.data), off+cap)]
				w := x.dt.Width()
				raw = raw[:len(raw)/w*w]
				a, ok := stockFPEEncode3636(x.dt, raw)
				b, ok2 := ncNumcoreFPEEncode(x.dt, raw)
				if ok != ok2 || !ok || !bytes.Equal(a, b) {
					t.Fatal("exact FPE wire", x.Name, cap, off)
				}
				x0, e := stockFPEDecode3636(x.dt, a, len(raw)/w)
				if e != nil || !bytes.Equal(x0, raw) {
					t.Fatal("stock decode", x.Name, e)
				}
				x1, e := ncNumcoreFPEDecode(x.dt, b, len(raw)/w)
				if e != nil || !bytes.Equal(x1, raw) {
					t.Fatal("candidate decode", x.Name, e)
				}
			}
		}
	}
	// Paired, alternating-order actual BF16 paths; time does not include
	// source acquisition, outer pack compression, or full model restore.
	type sample struct {
		Encode, Decode time.Duration
		Alloc          uint64
	}
	for _, size := range []int{8192, 65536, 262144} {
		var a, b []sample
		for round := 0; round < 5; round++ {
			for _, next := range []bool{round%2 != 0, round%2 == 0} {
				var m sample
				for _, x := range p[:23] {
					for off := 0; off < len(x.data); off += size {
						raw := x.data[off:min(len(x.data), off+size)]
						enc := stockFPEEncode3636
						dec := stockFPEDecode3636
						if next {
							enc = ncNumcoreFPEEncode
							dec = ncNumcoreFPEDecode
						}
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						wire, ok := enc(ncNumcoreDBF16, raw)
						m.Encode += time.Since(start)
						start = time.Now()
						got, e := dec(ncNumcoreDBF16, wire, len(raw)/2)
						m.Decode += time.Since(start)
						runtime.ReadMemStats(&after)
						m.Alloc += after.TotalAlloc - before.TotalAlloc
						if !ok || e != nil || !bytes.Equal(got, raw) {
							t.Fatal("paired exact")
						}
					}
				}
				if next {
					b = append(b, m)
				} else {
					a = append(a, m)
				}
				t.Logf("actual cap=%d round=%d candidate=%v encode=%s decode=%s alloc=%d", size, round, next, m.Encode, m.Decode, m.Alloc)
			}
		}
		med := func(x []sample, decode bool) time.Duration {
			q := make([]time.Duration, len(x))
			for i, v := range x {
				if decode {
					q[i] = v.Decode
				} else {
					q[i] = v.Encode
				}
			}
			sort.Slice(q, func(i, j int) bool { return q[i] < q[j] })
			return q[len(q)/2]
		}
		t.Logf("actual cap=%d median stock/candidate encode=%s/%s decode=%s/%s", size, med(a, false), med(b, false), med(a, true), med(b, true))
	}
}
