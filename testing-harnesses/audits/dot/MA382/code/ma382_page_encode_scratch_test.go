package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA382PageScratch(t *testing.T) {

	for _, n := range []int{8192, 32768} {
		for _, shape := range []string{"narrow", "wide-dictionary", "wide-keys"} {
			rows := lr202Rows(1)
			rows = append(rows, rows...)
			rows = rows[:n]
			for i := range rows {
				ext := ""
				if shape == "wide-keys" {
					ext = "/" + strings.Repeat("x", i%95)
				}
				rows[i].key = fmt.Sprintf("asset/%08d", i) + ext
				if shape == "wide-dictionary" {
					rows[i].value.contentType = fmt.Sprintf("application/type-%04d", i%64)
				}
			}
			var want [32]byte
			var expected map[[32]byte][]byte
			for i, mode := range []int{0, 2, 2, 0, 0, 2} {
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				started := time.Now()
				got := map[[32]byte][]byte{}
				key := sha256.Sum256([]byte("page allocation fixture"))
				mk := newMetadataTree
				if mode == 2 {
					mk = newMetadataTreeBorrowed382
				}
				b := mk(key, func(id [32]byte, raw []byte) error {
					if mode == 2 {
						got[id] = bytes.Clone(raw)
					} else {
						got[id] = raw
					}
					return nil
				})
				for _, row := range rows {
					if e := b.add([]byte(row.key), &row.value); e != nil {
						t.Fatal(e)
					}
				}
				root, e := b.finish()
				if e != nil {
					t.Fatal(e)
				}
				us := time.Since(started).Microseconds()
				runtime.ReadMemStats(&y)
				if i == 0 {
					want = root.sum
					expected = got
				}
				if want != root.sum || len(expected) != len(got) {
					t.Fatal("tree shape differs", mode)
				}
				for id, v := range got {
					if !bytes.Equal(v, expected[id]) {
						t.Fatal("page bytes differ", mode)
					}
				}
				t.Logf("MA382 rows %d shape %s mode %d i %d pages %d elapsed_us %d alloc_B %d", n, shape, mode, i, len(got), us, y.TotalAlloc-x.TotalAlloc)
			}
		}
	}
}
