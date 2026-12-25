package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogLedger526Lifecycle(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "elf116-corpus/rg-15.1.0.elf"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	body := func(i int) []byte { return raw[i*32768 : i*32768+16384] }
	for i := 0; i < 32; i++ {
		p := body(i)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), sink: looseSink{s.newCASBatch()}})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("k/%03d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = compactStore(dir, compactOptions{Tier: tierHot, TargetBytes: 1 << 20, MinBytes: 1, Compress: false, Layout: layoutLocality}); e != nil {
		t.Fatal(e)
	}
	s, e = openStoreWith(dir, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	opt := MaintOptions{GC: true, Repack: true, RecompressRaw: true, Compress: true, TargetBytes: 1 << 20, MaxLivePercent: 75, Wait: 2 * time.Second}
	for pass := 0; pass < 3; pass++ {
		if pass == 1 {
			for i := 0; i < 8; i++ {
				if e = s.DeleteObject("b", fmt.Sprintf("k/%03d", i)); e != nil {
					t.Fatal(e)
				}
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			if e != nil || len(pr.Versions) != 8 {
				t.Fatal("ordinary prune", e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		}
		rep, e := s.maintainOnline(context.Background(), opt)
		if e != nil {
			t.Fatal(e)
		}
		if s.maintFacts == nil {
			t.Fatal("native ledger not reached")
		}
		for _, f := range s.maintFacts.m {
			if f.present {
				t.Fatal("temporary mark escaped")
			}
		}
		t.Logf("pass=%d facts=%d selected=%d written=%d", pass, len(s.maintFacts.m), rep.CandidatePacks, rep.PacksWritten)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i := 8; i < 32; i++ {
		ent, m, e := s.headServed("b", fmt.Sprintf("k/%03d", i))
		if e != nil || ent.size != int64(len(body(i))) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, body(i)) {
			t.Fatal("exact survival", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep native proof", e, v.Issues)
	}
}
