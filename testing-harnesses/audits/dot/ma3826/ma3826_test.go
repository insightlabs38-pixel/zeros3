package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var ma3826Mode int

func TestMA3826CarColdAllocation(t *testing.T) {
	defer func() { ma3826Mode = 0 }()
	for _, which := range []string{"small", "wide", "wide-v2", "public-v2"} {
		t.Run(which, func(t *testing.T) {
			var raw []byte
			if which == "public-v2" {
				var e error
				raw, e = os.ReadFile(filepath.Join(os.Getenv("MA3826_ASSETS"), "sample-wrapped-v2.car"))
				mustOK(t, e)
			} else {
				n := 31
				if which == "wide" {
					n = 9871
				}
				if which == "wide-v2" {
					n = 1771
				}
				blocks := repTestBlocks(n, 75, int64(n)+3826)
				raw = repTestCAR(blocks)
				if which == "wide-v2" {
					raw = repTestCARv2(raw, blocks)
				}
			}
			pr, e := buildCAR(bytes.NewReader(raw), int64(len(raw)))
			mustOK(t, e)
			h, tab, tail := pr.marshalParts()
			mem := newRepMem()
			for _, r := range pr.refs {
				if mem.put(raw[r.srcOff:r.srcOff+r.length]) != r.sum {
					t.Fatal("source component hash changed")
				}
			}
			recipe := append(binary.AppendUvarint(nil, uint64(len(h))), h...)
			recipe = append(recipe, tail...)
			obj := &repObject{Kind: repKindCAR, Recipe: recipe, Size: int64(len(raw))}
			for i := 0; i < len(tab); i += 4096 {
				part := tab[i:min(i+4096, len(tab))]
				obj.Members = append(obj.Members, repMember{Role: repStored, SHA: mem.put(part), Size: int64(len(part))})
			}
			id := mem.putRep(obj)
			env := &repEnv{Src: mem, Limits: repProdLimits}
			call, e := env.open(id)
			mustOK(t, e)
			for mode := range 4 {
				ma3826Mode = mode
				x, e := carOfParse(call)
				mustOK(t, e)
				hd, mid, end := x.marshalParts()
				if !bytes.Equal(hd, h) || !bytes.Equal(mid, tab) || !bytes.Equal(end, tail) {
					t.Fatal("parsed recipe canonical parts changed")
				}
				n, sha, e := env.reconstruct(id, io.Discard)
				if e != nil || n != int64(len(raw)) || sha != sha256Sum(raw) {
					t.Fatalf("native replay geometry differs %v", e)
				}
			}
			rounds := 7
			if testRace {
				rounds = 1
			}
			for r := range rounds {
				for i := range 4 {
					mode := (i + r) % 4
					ma3826Mode = mode
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					for range 10 {
						parsed, e := carOfParse(call)
						if e != nil || len(parsed.refs) != len(pr.refs) || parsed.indexMode != pr.indexMode {
							t.Fatalf("parsed cold geometry differs: %v", e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					t.Logf("MA3826 price name=%s refs=%d table=%d members=%d round=%d arm=%d ns=%d alloc=%d mallocs=%d", which, len(pr.refs), len(tab), len(obj.Members), r, mode, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs)
				}
			}
			t.Log(fmt.Sprintf("MA3826 exact: %s native metadata and published original SHA", which))
		})
	}
}
