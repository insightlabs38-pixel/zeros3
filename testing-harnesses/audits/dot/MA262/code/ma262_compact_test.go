package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

var compactSink262 *servedManifest

func TestMA262CompactPanel(t *testing.T) {
	for _, kind := range []string{"json", "binary"} {
		for _, n := range []int{0, 1, 32, 512, 16384} {
			refs := make([]chunkRef, n)
			for i := range refs {
				refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), Length: int64(1 + i%500)}
			}
			var size int64
			for _, c := range refs {
				size += c.Length
			}
			m := buildManifestV1FromRefs(refs, size, sha256.Sum256([]byte("MA262")), "0123456789abcdef0123456789abcdef", "application/octet-stream", map[string]string{"a": "one", "b": "two"})
			m.ManifestUUID = "00000000-0000-7000-8000-000000000262"
			m.VersionID = "00000000-0000-7000-8000-000000000263"
			var data []byte
			var e error
			marshal := json.Marshal
			if kind == "binary" {
				marshal = func(v any) ([]byte, error) { return encodeBinaryManifest(v.(manifestV1)) }
			}
			data, e = marshal(m)
			if e != nil {
				t.Fatal(kind, n, e)
			}
			sum := sha256.Sum256(data)
			a, e := parseServedManifestReference262(data, m.ManifestUUID, sum)
			b, f := parseServedManifest(data, m.ManifestUUID, sum)
			if e != nil || f != nil || !reflect.DeepEqual(a, b) {
				t.Fatal(kind, n, e, f)
			}
			if kind == "binary" {
				for _, k := range []int{4, 7, 16, len(data) / 2, len(data) - 1} {
					_, e := parseServedManifestReference262(data[:k], m.ManifestUUID, sum)
					_, f := parseServedManifest(data[:k], m.ManifestUUID, sum)
					if fmt.Sprint(e) != fmt.Sprint(f) {
						t.Fatal(n, k, e, f)
					}
				}
				copy(data, make([]byte, len(data)))
				if !reflect.DeepEqual(a, b) {
					t.Fatal("borrowed compact output", n)
				}
				data, e = marshal(m)
				if e != nil {
					t.Fatal(e)
				}
			}
			count := 128
			if n > 10000 {
				count = 6
			}
			for r := range 7 {
				for arm := range 3 {
					j := (r + arm) % 3
					runtime.GC()
					var h0, h1 runtime.MemStats
					runtime.ReadMemStats(&h0)
					start := time.Now()
					for range count {
						if j == 1 {
							compactSink262, e = parseServedManifest(data, m.ManifestUUID, sum)
						} else {
							compactSink262, e = parseServedManifestReference262(data, m.ManifestUUID, sum)
						}
						if e != nil {
							t.Fatal(kind, n, j, e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&h1)
					fmt.Printf("MA262 %s %d %d %d %d %d %d\n", kind, n, r, j, count, h1.TotalAlloc-h0.TotalAlloc, ns)
				}
			}
		}
	}
}

func parseServedManifestReference262(data []byte, id string, sha [32]byte) (*servedManifest, error) {
	if pre, post, sums, ends, ok := scanCanonicalChunks(data); ok {
		spliced := make([]byte, 0, len(pre)+2+len(post))
		spliced = append(append(append(spliced, pre...), '[', ']'), post...)
		var man manifestV1
		if err := json.Unmarshal(spliced, &man); err != nil {
			return nil, fmt.Errorf("manifest %s is corrupt: %w", id, err)
		}
		if len(man.Chunks) == 0 { // a second "chunks" member would have refilled it: decode the slow way
			man.Chunks = nil
			sm := &servedManifest{man: man, sha: sha, sums: sums, ends: ends}
			return sm, sm.check()
		}
	}
	var man manifestV1
	if err := unmarshalManifest(data, &man); err != nil {
		return nil, fmt.Errorf("manifest %s is corrupt: %w", id, err)
	}
	return newServedManifest(man, sha)
}
