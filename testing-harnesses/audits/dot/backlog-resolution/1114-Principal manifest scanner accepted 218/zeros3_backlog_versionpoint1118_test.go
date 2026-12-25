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

func scanNamespaceHistory1118Oracle(payload, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte), wanted string, point, exactErrors bool) ([]byte, nsHistoryPointMatch, error) {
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

func (g *nsGen) decodeHistoryPoint1118Oracle(payload []byte, id string) (*historyVersionEntry, error) {
	var uuidScratch [36]byte
	_, match, err := scanNamespaceHistory1118Oracle(payload, uuidScratch[:0], g.strs, nil, id, true, true)
	if err != nil || match.raw == nil {
		return nil, err
	}
	// The selected row uses the same format decoder as a full list.
	buf := make([]byte, 1, 1+len(match.raw))
	buf[0] = 1
	rows, err := g.decodeHistory(append(buf, match.raw...))
	if err != nil {
		return nil, err
	}
	rows[0].seq += match.priorSeq
	return rows[0], nil
}

func (s *Store) findHistoryVersion1118Oracle(bucket, key, version string) (*historyVersionEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.buckets[bucket]; !exists {
		return nil, errNoSuchBucket
	}
	list, payload, disk, err := s.histSourceCK(nsKey(bucket, key))
	if err != nil {
		return nil, err
	}
	if disk {
		entry, err := s.ns.hist.g.decodeHistoryPoint1118Oracle(payload, version)
		if err != nil {
			return nil, s.ns.fail(err)
		}
		if entry == nil {
			return nil, errNoSuchVersion
		}
		return entry, nil
	}
	for _, e := range list {
		if e.versionID == version {
			return e, nil
		}
	}
	return nil, errNoSuchVersion
}
func TestBacklogVersionPoint1118(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1118_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"))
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
			for k := 0; k < 4; k++ {
				key := fmt.Sprint(k)
				for j := 0; j <= depth; j++ {
					off := (j*1097 + k*91) % (len(src) - 2048)
					if _, e = s.PutObject("b", key, src[off:off+2048], "", nil); e != nil {
						t.Fatal(e)
					}
				}
				rows, _, e := s.ListVersions("b", key)
				if e != nil {
					t.Fatal(e)
				}
				if _, _, e = s.RestoreObjectVersion("b", key, rows[0].versionID); e != nil {
					t.Fatal(e)
				}
				if _, e = s.PutObject("b", key, []byte("new tail"), "", nil); e != nil {
					t.Fatal(e)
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
			type q struct {
				key, id string
				want    *historyVersionEntry
			}
			var qs []q
			for k := 0; k < 4; k++ {
				key := fmt.Sprint(k)
				rows, _, e := s.ListVersions("b", key)
				if e != nil {
					t.Fatal(e)
				}
				s.mu.Lock()
				_, _, disk, e := s.histSourceCK(nsKey("b", key))
				s.mu.Unlock()
				if e != nil || !disk {
					t.Fatal("persisted", e)
				}
				for _, r := range rows {
					want, e := s.findHistoryVersion1118Oracle("b", key, r.versionID)
					got, e2 := s.findHistoryVersion("b", key, r.versionID)
					if e != nil || e2 != nil || !reflect.DeepEqual(want, got) || !reflect.DeepEqual(r, got) {
						t.Fatal("full lookup identity", key, r.versionID, e, e2)
					}
					qs = append(qs, q{key, r.versionID, r})
				}
			}
			for trial := 0; trial < 6; trial++ {
				for j := 0; j < 2; j++ {
					mode := (trial + j) % 2
					fn := s.findHistoryVersion1118Oracle
					if mode == 1 {
						fn = s.findHistoryVersion
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 8192; i++ {
						q := qs[(i*37)%len(qs)]
						got, e := fn("b", q.key, q.id)
						if e != nil || got.versionID != q.id || got.manifestUUID != q.want.manifestUUID || got.seq != q.want.seq || got.manifestSHA256 != q.want.manifestSHA256 {
							t.Fatal("exact query", e)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("versionpoint1118 depth=%d trial=%d mode=%d ops=8192 wall_ns=%d alloc=%d", depth, trial, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
		})
	}
}
