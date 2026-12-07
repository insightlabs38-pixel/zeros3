package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA291NativeContextCarry(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	t.Setenv("ZEROS3_MAINT_WORKERS", "4")
	phrase := []byte("native archive content grows while object versions share a logical range of text.\n")
	stamp := bytes.Repeat(phrase, 130)
	writer, e := s.newPackBuilder(tierWarm, newPackCompressor(), 24)
	if e != nil {
		t.Fatal(e)
	}
	defer writer.Abort()
	for i := range 24 {
		body := append(bytes.Clone(stamp[i:i+2048]), []byte(fmt.Sprintf("record:%d;", i))...)
		writer.Add(sha256.Sum256(body), body)
	}
	path, entries, e := writer.Finish()
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var batch []compactCandidate
	recs := map[[32]byte]coldCarryRec{}
	var key [32]byte
	key[0] = 1
	for _, e := range entries {
		if e.codec != packCodecDeflate {
			t.Fatal("expected compressed source")
		}
		batch = append(batch, compactCandidate{sum: e.sha, size: int64(e.logical)})
		recs[e.sha] = coldCarryRec{f: f, e: e, dict: key}
	}
	for rejected := range 2 {
		ctx := bytes.Clone(stamp[:8192])
		if rejected == 1 {
			for k := range 97 {
				ctx[4000+k] = byte(200 + k%25)
			}
		}
		var expect map[[32]byte][32]byte
		for r := range 6 {
			for q := range 3 {
				arm := (q + r) % 3
				cc := &coldCarry{verified: make(map[[32]byte][32]byte)}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var ok bool
				if arm == 1 {
					ok = cc.liveCovered(ctx, recs, key, batch, packDictValue{})
				} else {
					ok = cc.liveCovered291Old(ctx, recs, key, batch, packDictValue{})
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if ok != (rejected == 0) || ok && len(cc.verified) != len(batch) || !ok && len(cc.verified) != 0 {
					t.Fatal("receipt state", r, arm, ok, len(cc.verified))
				}
				if expect == nil {
					expect = cc.verified
				} else {
					if len(expect) != len(cc.verified) {
						t.Fatal("proof cardinality")
					}
					for k, v := range expect {
						if cc.verified[k] != v {
							t.Fatal("payload witness changed")
						}
					}
				}
				fmt.Printf("MA291NATIVE %d %d %d %d %d %d\n", rejected, r, arm, len(cc.verified), b.TotalAlloc-a.TotalAlloc, ns)
			}
			if testing.Short() {
				break
			}
		}
	}
}
