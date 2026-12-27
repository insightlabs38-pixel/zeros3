package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestBacklogScopedFeedRetention2283(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "auto")
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("scope2283"))
	must(s.CreateBucket("other2283"))
	_, e = s.PutObject("scope2283", "live/actual", raw[:512], "application/octet-stream", nil)
	must(e)
	cred := Credentials{AccessKeyID: "LOCAL2283", SecretAccessKey: "ScopedFeedRetention"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	opt := ConsumeConfig{Source: "changes:s3://scope2283/live/", Tree: newUUIDv7(), Shards: 8}
	r, e := Consume(ctx, cfg, opt)
	must(e)
	idle, e := Consume(ctx, cfg, opt)
	must(e)
	if idle.Generation != r.Generation || idle.Offset != r.Offset {
		t.Fatal("initial idle")
	}
	for stage := 0; stage < 3; stage++ {
		for i := 0; i < 512; i++ {
			at := (stage*512 + i) * 181
			_, e = s.PutObject("other2283", fmt.Sprintf("overwritten/%d", i%8), raw[at:at+128], "application/octet-stream", nil)
			must(e)
		}
		end, seq := s.journalEnd()
		rep, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, fold: true})
		must(e)
		if rep.Fold != nil && rep.Fold.Error != "" {
			t.Fatal("native fold", rep.Fold)
		}
		status, e := s.ChangesStatus()
		must(e)
		t.Logf("actual fold stage=%d head=%d oldest=%d folded=%d", stage, status.Head, status.Oldest, status.Folded)
	}
	status, e := s.ChangesStatus()
	must(e)
	if status.Folded <= uint64(r.Offset) {
		t.Fatal("expected actual retained-history cut", status, r.Offset)
	}
	if _, e = Consume(ctx, cfg, opt); !errors.Is(e, errConsumeGap) {
		t.Fatal("unavailable old cursor must refuse", e)
	}
	h, e := openConsumer(cfg, opt.Tree, 0)
	must(e)
	if h.gen != r.Generation || h.p.Offset != r.Offset {
		t.Fatal("gap refusal mutated state")
	}
	h.close()
	// Actual new matching source update before explicit snapshot resync.
	_, e = s.PutObject("scope2283", "live/actual", raw[1000:2000], "application/octet-stream", nil)
	must(e)
	opt.Resync = true
	next, e := Consume(ctx, cfg, opt)
	must(e)
	if next.Gap == nil || next.Gap.From != r.Offset || next.Offset <= r.Offset || next.Generation <= r.Generation {
		t.Fatal("explicit resync gap", next)
	}
	h, e = openConsumer(cfg, opt.Tree, 0)
	must(e)
	if h.gen != next.Generation || h.p.Offset != next.Offset || len(h.p.Gaps) != 1 {
		t.Fatal("durable exact resync receipt", h.p)
	}
	h.close()
	idle, e = Consume(ctx, cfg, opt)
	must(e)
	if idle.Generation != next.Generation || idle.Offset != next.Offset || idle.Generations != 0 {
		t.Fatal("resync repeated idle", idle)
	}
	ck, e := CheckConsumer(ctx, cfg, opt.Tree, idle.Generation)
	must(e)
	if !ck.Equal {
		t.Fatal("exact resynced state", ck)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
