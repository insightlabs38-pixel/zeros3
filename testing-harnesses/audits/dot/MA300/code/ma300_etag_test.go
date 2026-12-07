package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA300MultipartETagDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(300, 1))
	cases := []string{"", "x", strings.Repeat("3", 31), strings.Repeat("3", 33), strings.Repeat("f", 32), strings.Repeat("F", 32), strings.Repeat("α", 16), strings.Repeat("F", 31) + "z"}
	for range 12500 {
		var md [16]byte
		for j := range md {
			md[j] = byte(rng.Uint32())
		}
		enc := hex.EncodeToString(md[:])
		cases = append(cases, enc)
		if rng.IntN(4) == 0 {
			cases = append(cases, strings.ToUpper(enc))
		}
	}
	for i, v := range cases {
		parts := []*multipartPart{{partNumber: 123, etag: strings.Repeat("a", 32)}, {partNumber: i, etag: v}}
		a, b := stockMultipartETag300(parts)
		c, d := multipartETag(parts)
		if a != c || fmt.Sprint(b) != fmt.Sprint(d) {
			t.Fatal(i, v, a, c, b, d)
		}
	}
	for _, parts := range [][]*multipartPart{nil, {}, {{partNumber: 100, etag: strings.Repeat("f", 32)}}} {
		a, b := stockMultipartETag300(parts)
		c, d := multipartETag(parts)
		if a != c || fmt.Sprint(b) != fmt.Sprint(d) {
			t.Fatal("border", a, c, b, d)
		}
	}
	if testing.Short() {
		return
	}
	for _, n := range []int{1, 32, 512, 10000} {
		var parts []*multipartPart
		for i := range n {
			digest := md5.Sum(fmt.Appendf(nil, "generated multipart body %d", i))
			tag := hex.EncodeToString(digest[:])
			if i%4 == 0 {
				tag = strings.ToUpper(tag)
			}
			parts = append(parts, &multipartPart{partNumber: i + 1, etag: tag})
		}
		want, er := stockMultipartETag300(parts)
		if er != nil {
			t.Fatal(er)
		}
		for r := range 7 {
			for q := range 3 {
				arm := (q + r) % 3
				fn := stockMultipartETag300
				if arm == 1 {
					fn = multipartETag
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				count := max(35, min(50000, 750000/n))
				for range count {
					if got, e := fn(parts); e != nil || got != want {
						t.Fatal(n, arm, e, got, want)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("MA300 %d %d %d %d %d %d\n", n, r, arm, count, b.TotalAlloc-a.TotalAlloc, ns)
			}
		}
	}
}
