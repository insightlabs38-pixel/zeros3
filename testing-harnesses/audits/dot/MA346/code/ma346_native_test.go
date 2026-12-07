package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"syscall"
	"testing"
	"time"
)

func TestMA346Native(t *testing.T) {
	dir := os.Getenv("MA346_STORED_FIXTURE")
	if dir == "" {
		t.Skip("generated fixture not supplied")
	}
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rr, err := s.reachabilityScan(false, nil)
	if err != nil || !rr.OK() {
		t.Fatal(err)
	}
	count := len(rr.ManifestSHA)
	st := s.packSnap()
	l := rr.liveSet()
	if len(st.levels) != 1 || st.levels[0].disk != nil || st.levels[0].run != nil || st.gone != nil {
		t.Fatal("one resident locator level required")
	}
	if n := len(st.levels[0].recs); n < 32768 || (count == 256) != (l.chunks.len()+l.manifests.len() <= n/8) {
		t.Fatal(n, count)
	}
	u := packUsagesForState(st, l)
	digest := func(v any) [32]byte {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return sha256.Sum256(b)
	}
	fmt.Printf("MA346_EQ count %d census %x\n", count, digest(u))
	for i := 0; i < 13; i++ {
		start := time.Now()
		var got []packUsage
		for range 12 {
			got = packUsagesForState(st, l)
		}
		elapsed := time.Since(start).Nanoseconds() / 12
		if !reflect.DeepEqual(u, got) {
			t.Fatal("unstable pack census")
		}
		fmt.Printf("MA346_BENCH %d %d\n", count, elapsed)
	}
	pre, err := s.computeStats(statsScope{})
	if err != nil || pre.PackedLiveChunkCount <= 0 {
		t.Fatal(err, pre.PackSummary)
	}
	fmt.Printf("MA346_EQ pre %x\n", digest(pre.PackSummary))
	opt := defaultMaintOptions()
	cpu := ma346CPU()
	start := time.Now()
	r, err := s.maintainOnline(context.Background(), opt)
	fmt.Printf("MA346_MAINT %d %d %d\n", count, time.Since(start).Nanoseconds(), ma346CPU()-cpu)

	if err != nil || !r.LiveSetOK {
		t.Fatal(err, r)
	}
	v, err := s.Verify(true)
	if err != nil || len(v.Issues) > 0 {
		t.Fatal(err, v.Issues)
	}
	post, err := s.computeStats(statsScope{})
	if err != nil || pre.PackedLiveChunkCount != post.PackedLiveChunkCount {
		t.Fatal(err, post.PackSummary)
	}
	if count == 256 && (r.CandidatePacks == 0 || r.PacksWritten == 0 || r.RecordsCopied == 0 || r.NetBytesReclaimed <= 0) {
		t.Fatal("no rewrite occurred", r)
	}
	fmt.Printf("MA346_EQ candidate %d copied %d retired %d written %d net %d post %x\n", r.CandidatePacks, r.RecordsCopied, r.PacksRetired, r.BytesWritten, r.NetBytesReclaimed, digest(post.PackSummary))
}

func ma346CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
