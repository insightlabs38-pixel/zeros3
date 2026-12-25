package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Test-only controlled scanner: full row consumption and errors unchanged, manifest comparison before alias.
func scanManifestIdentity1108(payload, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte), wanted string, point, exactErrors bool) ([]byte, nsHistoryPointMatch, error) {
	var result nsHistoryPointMatch
	var previousSeq uint64
	var wantedUUID [16]byte
	var packedWanted bool
	if point {
		wantedUUID, packedWanted = nsParseUUID(wanted)
		if packedWanted {
			var keyText [36]byte
			packedWanted = string(nsAppendUUID(keyText[:0], wantedUUID[:])) == wanted
		}
	}
	r := nsReader{b: payload, strs: strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return scratch, result, errNSCorrupt
	}
	for range n {
		start, prior := r.b, previousSeq
		fl := r.take(1)
		if r.err != nil {
			return scratch, result, r.err
		}
		flags := fl[0]
		previousSeq += r.uv()
		if flags&nsFlagUTC != 0 {
			r.uv() // seconds, zigzag varint
			r.uv()
		} else if when := r.lenBytes(); exactErrors || r.err == nil {
			var t time.Time
			if err := t.UnmarshalBinary(when); err != nil {
				if exactErrors {
					return scratch, result, err
				}
				r.fail()
			}
		}
		r.skipRef()
		r.skipRef()
		var sha [32]byte
		copy(sha[:], r.take(sha256.Size))
		if int64(r.uv()) < 0 {
			r.fail()
		}
		var version []byte
		packed := flags&nsFlagUUID != 0
		if point {
			if packed {
				version = r.take(16)
			} else {
				version = r.lenBytes()
			}
			if flags&nsFlagETag != 0 {
				r.take(16)
			} else {
				r.lenBytes()
			}
		} else {
			scratch = r.identityUUID(flags, scratch[:0])
		}
		// Manifest comparison uses the principal ID, never the optional history version alias.
		manifestMatched := point && ((packed && packedWanted && bytes.Equal(version, wantedUUID[:])) || (!packed && string(version) == wanted))
		if flags&nsFlagVersionID != 0 {
			packed = flags&nsFlagIDUUID != 0
			if packed {
				version = r.take(16)
			} else {
				version = r.lenBytes()
			}
		}
		if r.err != nil {
			return scratch, result, r.err
		}
		if manifestMatched && result.raw == nil {
			result = nsHistoryPointMatch{raw: start[:len(start)-len(r.b)], priorSeq: prior}
		}
		if fn != nil {
			fn(scratch, sha)
		}
	}
	if len(r.b) != 0 {
		return scratch, result, errNSCorrupt
	}
	return scratch, result, nil
}

func manifestLive1108Ref(s *Store, bucket, key, uuid string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.buckets[bucket] != nil {
		e, err := s.objFind(bucket, key)
		if err != nil || (e != nil && e.manifestUUID == uuid) {
			return true
		}
	}
	list, payload, disk, err := s.histSourceCK(nsKey(bucket, key))
	if err != nil {
		return true
	}
	if disk {
		var scratch [36]byte
		_, match, err := scanManifestIdentity1108(payload, scratch[:0], s.ns.hist.g.strs, nil, uuid, true, true)
		if err != nil {
			s.ns.fail(err)
			return true
		}
		return match.raw != nil
	}
	for _, h := range list {
		if h.manifestUUID == uuid {
			return true
		}
	}
	return false
}
func TestBacklogManifestLive1108(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1108_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, depth := range []int{16, 128, 512} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const nkeys = 4
			for k := 0; k < nkeys; k++ {
				key := fmt.Sprintf("series/%d", k)
				for j := 0; j <= depth; j++ {
					off := (j*977 + k*73) % (len(src) - 1024)
					if _, e = s.PutObject("b", key, src[off:off+1024], "", nil); e != nil {
						t.Fatal(e)
					}
				}
				rows, _, e := s.ListVersions("b", key)
				if e != nil || len(rows) != depth {
					t.Fatal(e, len(rows))
				}
				for i := 0; i < 2; i++ {
					if _, _, e = s.RestoreObjectVersion("b", key, rows[0].versionID); e != nil {
						t.Fatal(e)
					}
					if _, e = s.PutObject("b", key, []byte(fmt.Sprintf("tail %d/%d", k, i)), "", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			type query struct {
				key, id, kind string
				want          bool
			}
			var queries []query
			aliases := 0
			for k := 0; k < nkeys; k++ {
				key := fmt.Sprintf("series/%d", k)
				rows, cur, e := s.ListVersions("b", key)
				if e != nil || cur == nil {
					t.Fatal(e)
				}
				s.mu.Lock()
				_, _, disk, e := s.histSourceCK(nsKey("b", key))
				s.mu.Unlock()
				if e != nil || !disk {
					t.Fatal("native history not persisted", e)
				}
				manifest := map[string]bool{cur.manifestUUID: true}
				for _, r := range rows {
					manifest[r.manifestUUID] = true
				}
				queries = append(queries, query{key, cur.manifestUUID, "current", true}, query{key, rows[0].manifestUUID, "archive", true}, query{key, rows[len(rows)/2].manifestUUID, "archive", true}, query{key, "00000000-0000-0000-0000-000000000000", "absent", false})
				for _, r := range rows {
					if r.versionID != r.manifestUUID {
						aliases++
						queries = append(queries, query{key, r.versionID, "alias", manifest[r.versionID]})
					}
				}
			}
			if aliases == 0 {
				t.Fatal("expected native history alias")
			}
			for _, q := range queries {
				if a, b := s.repManifestLive("b", q.key, q.id), manifestLive1108Ref(s, "b", q.key, q.id); a != q.want || b != q.want {
					t.Fatal("exact liveness", q, a, b)
				}
			}
			for _, kind := range []string{"current", "archive", "absent", "alias"} {
				var qs []query
				for _, q := range queries {
					if q.kind == kind {
						qs = append(qs, q)
					}
				}
				if len(qs) == 0 {
					t.Fatal(kind)
				}
				for trial := 0; trial < 5; trial++ {
					for j := 0; j < 2; j++ {
						mode := (trial + j) % 2
						fn := s.repManifestLive
						if mode == 1 {
							fn = func(bucket, key, uuid string) bool { return manifestLive1108Ref(s, bucket, key, uuid) }
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						for i := 0; i < 4096; i++ {
							q := qs[i%len(qs)]
							if fn("b", q.key, q.id) != q.want {
								t.Fatal(q)
							}
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("manifestlive1108 depth=%d kind=%s trial=%d mode=%d queries=4096 aliases=%d wall_ns=%d alloc=%d", depth, kind, trial, mode, aliases, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Native mutable overlay after adding a new current root retains all preceding archived identities.
			if _, e = s.PutObject("b", "series/0", []byte("new head"), "", nil); e != nil {
				t.Fatal(e)
			}
			for _, q := range queries {
				if a, b := s.repManifestLive("b", q.key, q.id), manifestLive1108Ref(s, "b", q.key, q.id); a != q.want || b != q.want {
					t.Fatal("overlay identity", q, a, b)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
		})
	}
}
