package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// readHead264 returns only the fields an HTTP HEAD/304 actually writes.
// Model the split without bypassing exact raw and binary record checks.
func readHead264(s *Store, id string, want [32]byte) (manifestV1, error) {
	if v := s.mcache.peek(want, id); v != nil {
		return v.man, nil
	}
	data, e := s.loadManifestBytes(id, want)
	if e != nil {
		return manifestV1{}, fmt.Errorf("%w: %v", errManifestUnavailable, e)
	}
	if sha256.Sum256(data) != want {
		return manifestV1{}, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	if !bytes.HasPrefix(data, []byte(manifestBinMagic)) {
		v, e := parseServedManifest(data, id, want)
		if e != nil {
			return manifestV1{}, fmt.Errorf("%w: %v", errManifestUnavailable, e)
		}
		return v.man, nil
	}
	m, e := decodeBinaryManifestFields162(data, false)
	if e != nil {
		return manifestV1{}, fmt.Errorf("%w: manifest %s is corrupt: %v", errManifestUnavailable, id, e)
	}
	return m, nil
}

func TestMA264HeadThenGetPanel(t *testing.T) {
	for _, bin := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = bin
		for _, n := range []int{32, 512, 16384} {
			rows := make([]chunkRef, n)
			for i := range rows {
				rows[i] = chunkRef{fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i, " head")))), 8}
			}
			m := buildManifestV1FromRefs(rows, int64(8*n), sha256.Sum256([]byte("MA264")), "0123456789abcdef0123456789abcdef", "application/octet-stream", map[string]string{"test": "heads"})
			id, h, e := s.publishManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			want, e := s.loadServedManifest(id, h)
			if e != nil {
				t.Fatal(e)
			}
			steps := 48
			if n > 1024 {
				steps = 12
			}
			for scenario := range 4 {
				for rp := range 7 {
					for q := range 3 {
						arm := (rp + q) % 3
						runtime.GC()
						var h0, h1 runtime.MemStats
						runtime.ReadMemStats(&h0)
						now := time.Now()
						for step := range steps {
							if scenario != 1 || step == 0 {
								s.mcache.purge()
							}
							var hdr manifestV1
							if arm == 1 {
								hdr, e = readHead264(s, id, h)
							} else {
								var v *servedManifest
								v, e = s.servedManifest(id, h)
								if e == nil {
									hdr = v.man
								}
							}
							if e != nil || !reflect.DeepEqual(want.man, hdr) {
								t.Fatal(bin, n, arm, scenario, e)
							}
							if scenario == 2 || scenario == 3 && step%8 == 0 {
								v, e := s.servedManifest(id, h)
								if e != nil || v.sum(n-1) != want.sum(n-1) || v.locate(int64(8*n-1)) != n-1 {
									t.Fatal(n, arm, e)
								}
							}
						}
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&h1)
						fmt.Printf("MA264 %v %d %d %d %d %d %d %d\n", bin, n, scenario, rp, arm, steps, h1.TotalAlloc-h0.TotalAlloc, ns)
					}
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
