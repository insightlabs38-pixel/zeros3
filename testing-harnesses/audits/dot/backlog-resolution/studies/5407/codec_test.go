package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWireIdenticalFastSpill5407(t *testing.T) {
	root := os.Getenv("ZS_ROOT5407")
	files := []string{"/tmp/zs-frontier5383/pages.bin", filepath.Join(root, "owner259/zeros3.go"), filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"), "/tmp/zs-tlc5398/yellow_tripdata_2025-01.parquet"}
	for i, file := range files {
		f, e := os.Open(file)
		if e != nil {
			t.Fatal(e)
		}
		var raw []byte
		if i == 2 {
			g, e := gzip.NewReader(f)
			if e != nil {
				t.Fatal(e)
			}
			raw, e = io.ReadAll(g)
			g.Close()
			if e != nil {
				t.Fatal(e)
			}
		} else {
			raw, e = io.ReadAll(f)
			if e != nil {
				t.Fatal(e)
			}
		}
		f.Close()
		t.Logf("source%d size%d SHA%x", i, len(raw), sha256.Sum256(raw))
		for _, size := range []int{16384, 65536} {
			var pages [][]byte
			count := (len(raw) + size - 1) / size
			step := max(1, count/64)
			for j := 0; j < count; j += step {
				p := raw[j*size : min(len(raw), (j+1)*size)]
				if len(p) >= 8192 {
					pages = append(pages, p)
				}
			}
			for _, slots := range []int{2048, 4096} {
				tab := make([]uint16, slots)
				old, newb := make([]byte, size), make([]byte, size)
				o1, o2 := make([]byte, size), make([]byte, size)
				var et1, et2, dt1, dt2 time.Duration
				okCount := 0
				for repeat := 0; repeat < 5; repeat++ {
					for _, p := range pages {
						lim := (len(p)+4095)/4096*4096 - 4096 - 9
						if lim < 1 {
							continue
						}
						var a, b []byte
						var ok, ok2 bool
						run1 := func() { s := time.Now(); a, ok = spillFast5401(p, old[:0:lim], tab); et1 += time.Since(s) }
						run2 := func() { s := time.Now(); b, ok2 = spillFast5407(p, newb[:0:lim], tab); et2 += time.Since(s) }
						if repeat%2 == 0 {
							run1()
							run2()
						} else {
							run2()
							run1()
						}
						if ok != ok2 || !bytes.Equal(a, b) {
							t.Fatal("wire mismatch", file, size, slots, ok, ok2, len(a), len(b))
						}
						if !ok {
							continue
						}
						okCount++
						dec1 := func() {
							s := time.Now()
							x, e := spillRead5401(a, o1[:len(p)])
							dt1 += time.Since(s)
							if e != nil || !bytes.Equal(x, p) {
								t.Fatal("old decode", e)
							}
						}
						dec2 := func() {
							s := time.Now()
							x, e := spillRead5407(b, o2[:len(p)])
							dt2 += time.Since(s)
							if e != nil || !bytes.Equal(x, p) {
								t.Fatal("new decode", e)
							}
						}
						if repeat%2 == 0 {
							dec1()
							dec2()
						} else {
							dec2()
							dec1()
						}
					}
				}
				t.Logf("source%d page%d slots%d trials%d admitted%d oldEnc%s newEnc%s oldDec%s newDec%s", i, size, slots, len(pages)*5, okCount, et1, et2, dt1, dt2)
			}
		}
	}
}
