package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1458CompactManifestAllocation(t *testing.T) {
	fns := []func([]byte, bool, bool) (manifestV1, []byte, error){decodeCompactManifest, ma1458Decode1, ma1458Decode2, ma1458Decode3}
	all := df71Manifests()
	checked := 0
	for i, m := range all {
		encoded, e := encodeCompactManifest(m)
		if e != nil {
			continue
		}
		for _, refs := range []bool{false, true} {
			for _, text := range []bool{false, true} {
				x, r, e := fns[0](encoded, refs, text)
				mustOK(t, e)
				for j := 1; j < 4; j++ {
					y, z, g := fns[j](encoded, refs, text)
					mustOK(t, g)
					if !reflect.DeepEqual(x, y) || !bytes.Equal(r, z) {
						t.Fatal("compact decode changed", i, refs, text, j)
					}
					if text && refs {
						back, e := encodeCompactManifest(y)
						mustOK(t, e)
						if !bytes.Equal(back, encoded) {
							t.Fatal("different compact bytes on roundtrip")
						}
					}
					checked++
				}
			}
		}
	}
	t.Logf("MA1458 exact differential_comparisons=%d", checked)
	if testing.Short() {
		return
	}
	simple := df66GoldenManifests()[0]
	simple.ObjectSHA256 = simple.Chunks[0].SHA256
	different := simple
	different.ObjectSHA256 = strings.Repeat("b4", 32)
	multipart := simple
	multipart.ETag = "0123456789abcdef0123456789abcdef-10239"
	multipart.VersionID = "null"
	rich := simple
	for i := 0; i < 64; i++ {
		rich.Metadata = append(rich.Metadata, metadataKV{Key: fmt.Sprintf("k%03d", i), Value: strings.Repeat("string-frag", i%9)})
	}
	wide := df66Manifest(1024, 0, 0, 0)
	for _, g := range []struct {
		name       string
		m          manifestV1
		refs, text bool
		reps       int
	}{
		{"typical", simple, true, true, 700},
		{"digest-different", different, true, true, 700},
		{"multipart", multipart, true, true, 700},
		{"metadata", rich, true, true, 120},
		{"wide", wide, true, true, 20},
		{"rows-only", simple, false, false, 700},
	} {
		encoded, e := encodeCompactManifest(g.m)
		mustOK(t, e)
		for p := 0; p < 7; p++ {
			for j := 0; j < 4; j++ {
				a := (p + j) % 4
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				for range g.reps {
					m, r, e := fns[a](encoded, g.refs, g.text)
					mustOK(t, e)
					runtime.KeepAlive(m)
					runtime.KeepAlive(r)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1458 timed lane=%s pair=%d arm=%d ns=%d alloc=%d count=%d", g.name, p, a, elapsed.Nanoseconds()/int64(g.reps), (post.TotalAlloc-pre.TotalAlloc)/uint64(g.reps), (post.Mallocs-pre.Mallocs)/uint64(g.reps))
			}
		}
	}
}
