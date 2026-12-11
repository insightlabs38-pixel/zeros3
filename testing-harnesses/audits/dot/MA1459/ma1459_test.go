package main

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1459CompactWriteAllocation(t *testing.T) {
	fns := []func(manifestV1) ([]byte, error){encodeCompactManifest, ma1459ExactCapacity, ma1459CapacityAndFirstDigest}
	total := 0
	for _, m := range df71Manifests() {
		b, e := fns[0](m)
		if e != nil {
			continue
		}
		for _, f := range fns[1:] {
			x, e := f(m)
			mustOK(t, e)
			if !bytes.Equal(b, x) || len(x) != cap(x) {
				t.Fatal("encoded bytes or capacity changed", len(b), len(x), cap(x))
			}
			total++
		}
	}
	t.Logf("MA1459 exact comparisons=%d", total)
	if testing.Short() {
		return
	}
	simple := df66GoldenManifests()[0]
	simple.ObjectSHA256 = simple.Chunks[0].SHA256
	diff := simple
	diff.ObjectSHA256 = strings.Repeat("b4", 32)
	multipart := simple
	multipart.ETag = "0123456789abcdef0123456789abcdef-2147483647"
	multipart.VersionID = "null"
	rich := simple
	for i := 0; i < 64; i++ {
		rich.Metadata = append(rich.Metadata, metadataKV{Key: fmt.Sprintf("k%03d", i), Value: strings.Repeat("string-frag", i%9)})
	}
	wide := df66Manifest(1024, 0, 0, 0)
	for _, g := range []struct {
		name string
		m    manifestV1
		reps int
	}{
		{"typical", simple, 700}, {"digest-different", diff, 700}, {"multipart", multipart, 700}, {"metadata", rich, 120}, {"wide", wide, 20},
	} {
		for p := 0; p < 7; p++ {
			for j := 0; j < 3; j++ {
				a := (p + j) % 3
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				var out []byte
				for range g.reps {
					var e error
					out, e = fns[a](g.m)
					mustOK(t, e)
					runtime.KeepAlive(out)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1459 timed lane=%s pair=%d arm=%d ns=%d alloc=%d count=%d capacity=%d len=%d", g.name, p, a, elapsed.Nanoseconds()/int64(g.reps), (post.TotalAlloc-pre.TotalAlloc)/uint64(g.reps), (post.Mallocs-pre.Mallocs)/uint64(g.reps), cap(out), len(out))
			}
		}
	}
}
