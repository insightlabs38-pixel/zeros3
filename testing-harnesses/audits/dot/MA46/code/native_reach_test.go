package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math/rand"
	"slices"
	"testing"
)

func ma46PinStore(t testing.TB, n int) *authLab {
	t.Helper()
	l := newAuthLab(t)
	for i := 0; i < n; i++ {
		raw := make([]byte, (cdcMaxChunkSize+1)+(i*11131)%191881)
		rand.New(rand.NewSource(int64(46000 + i))).Read(raw)
		k := fmt.Sprintf("p/%03d", i)
		l.put(k, raw)
		m := l.man(k)
		rec := &authRecord{SHA: sha256.Sum256(raw), Size: int64(len(raw)), Gen: 1, Form: authFormPin, Pieces: make([]authPiece, len(m.Chunks))}
		for j, v := range m.Chunks {
			sum, e := decodeHexSHA256(v.SHA256)
			if e != nil {
				t.Fatal(e)
			}
			rec.Pieces[j] = authPiece{SHA: sum, Len: v.Length}
		}
		if len(rec.Pieces) < 2 {
			t.Fatalf("expected content-defined pieces: %d", len(rec.Pieces))
		}
		if e := l.s.authPublish(rec); e != nil {
			t.Fatal(e)
		}
		if i%11 == 0 {
			l.put("alias/"+k, raw)
		}
	}
	return l
}
func ma46TableWire(tbl *digestTable) string {
	h := sha256.New()
	var b [8]byte
	for i, k := range tbl.keys {
		h.Write(k[:])
		binary.LittleEndian.PutUint64(b[:], uint64(tbl.lens[i]))
		h.Write(b[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func ma46ObserverWire(h hash.Hash, scope rootScope, bucket, key string, chunks []chunkRef) {
	fmt.Fprintf(h, "%d %s %s %d\n", scope, bucket, key, len(chunks))
	for _, v := range chunks {
		fmt.Fprintf(h, "%s %d\n", v.SHA256, v.Length)
	}
}
func TestMA46NativeReachability(t *testing.T) {
	g1CDCSpecific(t, "hook")
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			if grouped {
				b9Grouped(t, 8<<10)
			} else {
				authLegacyLayout(t)
			}
			l := ma46PinStore(t, 37)
			l.offline(func() {})
			raw, e := l.s.reachabilityScan(true, nil)
			if e != nil || !raw.OK() {
				t.Fatalf("binary reach: %v %+v", e, raw.issueTracker)
			}
			obsH := sha256.New()
			nc, nr := 0, 0
			obs, e := l.s.reachabilityScan(true, func(scope rootScope, bucket, key string, p []chunkRef) {
				ma46ObserverWire(obsH, scope, bucket, key, p)
				nr++
				nc += len(p)
			})
			if e != nil || !obs.OK() {
				t.Fatalf("observer reach: %v %+v", e, obs.issueTracker)
			}
			if !slices.Equal(raw.tbl.keys, obs.tbl.keys) || !slices.Equal(raw.tbl.lens, obs.tbl.lens) ||
				!slices.Equal(raw.AuthLive, obs.AuthLive) || !slices.Equal(raw.AuthOrphans, obs.AuthOrphans) ||
				raw.AuthFiles != 37 || raw.AuthPins != 37 || raw.AuthManifests != 41 || nr < 37 || nc != raw.tbl.len() {
				t.Fatalf("non-equivalent native scan: pins=%d files=%d auth manifests=%d scopes=%d refs=%d chunks=%d", raw.AuthPins, raw.AuthFiles, raw.AuthManifests, nr, nc, raw.tbl.len())
			}
			l.verifyOK("native reachability and lookup")
			t.Logf("MA46NATIVE grouped=%t manifests=%d pins=%d observer_calls=%d observed_refs=%d table=%s observer_sha=%x",
				grouped, raw.AuthManifests, raw.AuthPins, nr, nc, ma46TableWire(raw.tbl), obsH.Sum(nil))
		})
	}
}

func BenchmarkMA46NativeReach(b *testing.B) {
	b9Grouped(b, 32<<10)
	l := ma46PinStore(b, 64)
	for _, observer := range []bool{false, true} {
		b.Run(fmt.Sprintf("grouped/64/feed=%t", observer), func(b *testing.B) {
			var obs rootObserver
			if observer {
				obs = func(_ rootScope, _, _ string, p []chunkRef) { ma46BenchSink += len(p) }
			}
			b.ReportAllocs()
			for b.Loop() {
				r, e := l.s.reachabilityScan(false, obs)
				if e != nil || !r.OK() {
					b.Fatalf("scan %v %+v", e, r.issueTracker)
				}
				ma46BenchSink = r.tbl.len()
			}
		})
	}
}
