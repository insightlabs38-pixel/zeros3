package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func manifestLive1114Stock(s *Store, bucket, key, uuid string) bool {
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
		live := false
		_, _, err := scanNamespaceHistory1114Oracle(payload, scratch[:0], s.ns.hist.g.strs, func(id []byte, _ [32]byte) { live = live || string(id) == uuid }, "", false, true)
		if err != nil {
			s.ns.fail(err)
			return true
		}
		return live
	}
	for _, h := range list {
		if h.manifestUUID == uuid {
			return true
		}
	}
	return false
}
func TestBacklogManifestLive1114(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1114_ROOT")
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
				// Existing point-by-version and full-row consumers retain their separate identities.
				for i, r := range rows {
					if i != 0 && i != len(rows)/2 && i != len(rows)-1 && r.versionID == r.manifestUUID {
						continue
					}
					got, e := s.findHistoryVersion("b", key, r.versionID)
					if e != nil || !reflect.DeepEqual(got, r) {
						t.Fatal("exact existing version point", key, r.versionID, e)
					}
				}
				s.mu.Lock()
				_, raw, _, e := s.histSourceCK(nsKey("b", key))
				if e != nil {
					s.mu.Unlock()
					t.Fatal(e)
				}
				var ids []string
				var scratch [36]byte
				_, _, e = scanNamespaceHistory(raw, scratch[:0], s.ns.hist.g.strs, func(id []byte, _ [32]byte) { ids = append(ids, string(id)) }, "", false, true)
				s.mu.Unlock()
				if e != nil || len(ids) != len(rows) {
					t.Fatal("full scan", e, len(ids), len(rows))
				}
				for i, id := range ids {
					if id != rows[i].manifestUUID {
						t.Fatal("full manifest order", i, id, rows[i].manifestUUID)
					}
				}
				// Verify old version lookup output, including alias identity, against exact original scanner.
				strs := s.ns.hist.g.strs
				for _, r := range rows {
					if r.versionID == r.manifestUUID && r != rows[0] && r != rows[len(rows)/2] && r != rows[len(rows)-1] {
						continue
					}
					_, a, e := scanNamespaceHistory1114Oracle(raw, scratch[:0], strs, nil, r.versionID, true, true)
					_, b, e2 := scanNamespaceHistory(raw, scratch[:0], strs, nil, r.versionID, true, true)
					if e != nil || e2 != nil || a.priorSeq != b.priorSeq || !bytes.Equal(a.raw, b.raw) || a.raw == nil {
						t.Fatal("version point raw parity", key, r.versionID, e, e2)
					}
				}
				if k == 0 {
					for trial := 0; trial < 4; trial++ {
						for j := 0; j < 2; j++ {
							mode := (trial + j) % 2
							scan := scanNamespaceHistory1114Oracle
							if mode == 1 {
								scan = scanNamespaceHistory
							}
							at := time.Now()
							for i := 0; i < 1024; i++ {
								r := rows[(i*31)%len(rows)]
								_, m, e := scan(raw, scratch[:0], strs, nil, r.versionID, true, true)
								if e != nil || m.raw == nil {
									t.Fatal("point cost", e)
								}
							}
							t.Logf("manifestlive1114 depth=%d version_point_trial=%d mode=%d wall_ns=%d", depth, trial, mode, time.Since(at).Nanoseconds())
						}
					}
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
				if a, b := s.repManifestLive("b", q.key, q.id), manifestLive1114Stock(s, "b", q.key, q.id); a != q.want || b != q.want {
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
						fn := func(bucket, key, uuid string) bool { return manifestLive1114Stock(s, bucket, key, uuid) }
						if mode == 1 {
							fn = s.repManifestLive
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
						t.Logf("manifestlive1114 depth=%d kind=%s trial=%d mode=%d queries=4096 aliases=%d wall_ns=%d alloc=%d", depth, kind, trial, mode, aliases, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Native mutable overlay after adding a new current root retains all preceding archived identities.
			if _, e = s.PutObject("b", "series/0", []byte("new head"), "", nil); e != nil {
				t.Fatal(e)
			}
			for _, q := range queries {
				if a, b := s.repManifestLive("b", q.key, q.id), manifestLive1114Stock(s, "b", q.key, q.id); a != q.want || b != q.want {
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

// Exact stock scanner copied from DF175 solely as independent version/full-parse oracle.
func scanNamespaceHistory1114Oracle(payload, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte), wanted string, point, exactErrors bool) ([]byte, nsHistoryPointMatch, error) {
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
		if point && result.raw == nil &&
			((packed && packedWanted && bytes.Equal(version, wantedUUID[:])) ||
				(!packed && string(version) == wanted)) {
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
