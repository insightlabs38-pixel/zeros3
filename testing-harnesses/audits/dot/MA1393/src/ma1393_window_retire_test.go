package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMA1393WindowRetire(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	t.Setenv("ZEROS3_PACK_FDS", "256")
	const keys = 1200
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for rev := range 3 {
		for i := range keys {
			k := fmt.Sprintf("tenant-%d/p-%06d", i%5, i/5)
			width := 4096
			if i%3 == 0 {
				width = 1024
			}
			_, e = s.PutObject("b", k, df72Text(i+rev*10000, width), "text/plain", nil)
			mustOK(t, e)
		}
		s.sealSegments()
	}
	mustOK(t, s.Close())
	lr473ClusterMetadata.Store(true)
	defer lr473ClusterMetadata.Store(false)
	r, e := repackStore(root, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 2 << 20, Compress: true})
	mustOK(t, e)
	if r.PacksWritten == 0 {
		t.Fatal("fixture writer was not used")
	}
	lr473ClusterMetadata.Store(false)
	p, e := OpenStore(root)
	mustOK(t, e)
	keep := 0
	plan, e := p.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, e)
	mustOK(t, p.ApplyHistoryPrune(&plan))
	if plan.VersionsPruned != keys*2 {
		t.Fatal("incorrect saved history")
	}
	mustOK(t, p.Close())
	s = b4OpenMaint(t, root)
	defer s.Close()
	creds := Credentials{AccessKeyID: "AKIAMA1393LOCAL001", SecretAccessKey: "MA1393FixtureOnly00000000000000"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	read := func() ([]byte, error) {
		resp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
		data, e := io.ReadAll(resp.Body)
		ce := resp.Body.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("status %d", resp.StatusCode)
		}
		return data, nil
	}
	ma1391ReadWindows.Store(false)
	defer ma1391ReadWindows.Store(false)
	base, e := read()
	mustOK(t, e)
	if !bytes.Contains(base, []byte("<KeyCount>1000</KeyCount>")) {
		t.Fatal("wrong page size")
	}
	ma1391ReadWindows.Store(true)
	from := ma1391Accepted.Load()
	a, e := read()
	mustOK(t, e)
	if !bytes.Equal(a, base) || ma1391Accepted.Load() != from+1 {
		t.Fatal("fixture did not activate verified windows")
	}
	page, e := s.ListObjectsV2("b", "", "", "", 1000)
	mustOK(t, e)
	st0 := s.packSnap()
	keepIDs := map[string]bool{}
	for _, x := range page.contents {
		if l, ok := st0.lookup(x.entry.manifestSHA256); ok {
			keepIDs[st0.packs[l.pack].id] = true
		}
	}
	release := make(chan struct{})
	entered := make(chan struct{})
	swapped := make(chan struct{})
	var signalSwap sync.Once
	var one, unblock sync.Once
	letGo := func() { unblock.Do(func() { close(release) }) }
	oldHook := testHook
	testHook = func(key string) {
		if key == "ma1393-held-window" {
			one.Do(func() { close(entered); <-release })
		} else if key == hookMaintSwapped {
			signalSwap.Do(func() { close(swapped) })
		}
	}
	type reply struct {
		b []byte
		e error
	}
	done := make(chan reply, 1)
	joined := false
	defer func() {
		letGo()
		if !joined {
			<-done
		}
		testHook = oldHook
	}()
	from = ma1391Accepted.Load()
	go func() { var result reply; defer func() { done <- result }(); result.b, result.e = read() }()
	select {
	case <-entered:
	case a := <-done:
		joined = true
		t.Fatal("after patch, request did not reach the actual gated read", a.e)
	case <-time.After(10 * time.Second):
		t.Fatal("request did not reach window")
	}
	opt := defaultMaintOptions()
	opt.Wait = 16 * time.Second
	opt.MaxLivePercent = 100
	opt.MaxSourcePacks = 16
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	type maintResult struct {
		report MaintReport
		err    error
	}
	maintDone := make(chan maintResult, 1)
	go func() { r, e := s.maintainOnline(ctx, opt); maintDone <- maintResult{r, e} }()
	keepMaint := true
	defer func() {
		if keepMaint {
			letGo()
			cancel()
			<-maintDone
		}
	}()
	select {
	case <-swapped:
	case result := <-maintDone:
		keepMaint = false
		t.Fatal("maintenance completed without swap", result.err, result.report.CandidatePacks)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	current := s.packSnap()
	replaced := 0
	for _, p := range st0.packs {
		if !keepIDs[p.id] {
			continue
		}
		found := false
		for i, q := range current.packs {
			if q.id == p.id && !current.isGone(uint32(i)) {
				found = true
				break
			}
		}
		if !found {
			replaced++
			if _, e := os.Stat(p.path); e != nil {
				t.Fatal("serving operation did not hold old source", e)
			}
		}
	}
	if replaced == 0 {
		t.Fatal("maintenance swapped no source serving the held page")
	}
	select {
	case result := <-maintDone:
		keepMaint = false
		t.Fatal("maintenance completed before the serving operation released its epoch", result.err)
	default:
	}
	letGo()
	select {
	case result := <-done:
		joined = true
		mustOK(t, result.e)
		if !bytes.Equal(result.b, base) {
			t.Fatal("signed body changed after retirement")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("held request did not complete")
	}
	usedPrior := ma1391Accepted.Load() - from
	if usedPrior > 1 {
		t.Fatal("unexpected extra page acceptance")
	}
	result := <-maintDone
	keepMaint = false
	mustOK(t, result.err)
	if result.report.PacksRetired == 0 {
		t.Fatal("old source was not retired after the request")
	}
	for range 8 {
		got, e := read()
		mustOK(t, e)
		if !bytes.Equal(got, base) {
			t.Fatal("signed fallback changed")
		}
	}
	v, e := s.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatal("post-retire verify")
	}
	s.fds.mu.Lock()
	for _, d := range s.fds.m {
		if d.refs != 0 {
			s.fds.mu.Unlock()
			t.Fatal("window held descriptor", d.refs)
		}
	}
	s.fds.mu.Unlock()
	t.Logf("MA1393 retired=%d source_packs_replaced=%d held_window_used=%d exact_after_swap=9", result.report.PacksRetired, replaced, usedPrior)
}
