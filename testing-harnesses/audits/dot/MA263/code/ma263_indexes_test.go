package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

var sink263 uint64

func TestMA263NativeOffsetPanel(t *testing.T) {
	for _, n := range []int{512, 16383, 16384, 16385, 65536} {
		for f := range 2 {
			r := rand.New(rand.NewPCG(uint64(n), uint64(f+1)))
			rows := make([]chunkRef, n)
			var total int64
			for i := range rows {
				length := int64(cdcMaxChunkSize)
				if f == 1 {
					length = 1 + r.Int64N(cdcMaxChunkSize)
				}
				rows[i] = chunkRef{fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i, " offsets")))), length}
				total += length
			}
			m := buildManifestV1FromRefs(rows, total, sha256.Sum256([]byte("MA263")), "0123456789abcdef0123456789abcdef", "application/octet-stream", nil)
			m.ManifestUUID = "00000000-0000-7000-8000-000000000263"
			m.VersionID = "00000000-0000-7000-8000-000000000264"
			data, e := encodeBinaryManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(data)
			a, e := newServedManifest(m, h)
			c, g := parseServedManifest(data, m.ManifestUUID, h)
			if e != nil || g != nil || a.man.TotalLength != c.man.TotalLength || a.chunkCount() != c.chunkCount() {
				t.Fatal(n, e, g)
			}
			if (c.rel != nil) != (n >= 16384) {
				t.Fatal("wrong admission", n)
			}
			if c.rel != nil && int64(4*n-8*len(c.rel.blockEnd)-64) != a.cost-c.cost {
				t.Fatal("wrong cache charge", n, a.cost, c.cost)
			}
			for i := range n {
				x := a.start(i)
				if c.start(i) != x || c.length(i) != a.length(i) || c.sum(i) != a.sum(i) || c.locate(x) != i || c.locate(x+a.length(i)-1) != i {
					t.Fatal(n, i, x, c.start(i), c.length(i), c.locate(x))
				}
			}
			for _, x := range []int64{-1, total, total + 1} {
				if a.locate(x) != c.locate(x) {
					t.Fatal(n, total, x, a.locate(x), c.locate(x))
				}
			}
			q := make([]int64, 1<<15)
			for i := range q {
				q[i] = r.Int64N(total)
			}
			for rr := range 7 {
				for j := range 3 {
					arm := (rr + j) % 3
					m := a
					if arm == 1 {
						m = c
					}
					for op := range 2 {
						runtime.GC()
						now := time.Now()
						var sig uint64
						if op == 0 {
							for _, x := range q {
								i := m.locate(x)
								sig += uint64(m.start(i) + m.length(i))
							}
						}
						if op == 1 {
							for i := 0; i < n; i++ {
								sig += uint64(m.length(i)) + uint64(m.sum(i)[0])
							}
						}
						ns := time.Since(now).Nanoseconds()
						sink263 = sig
						fmt.Printf("MA263 %d %d %d %d %d %d %d %d %d\n", n, f, total, rr, arm, op, m.cost, ns, sig)
					}
				}
			}
		}
	}
}
