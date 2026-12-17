package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"
)

func buildWideMA5032(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	saved := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = saved }()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 4160 {
		k := fmt.Sprintf("wide/%04d", i)
		b := b4Body(17300+i, 2<<10)
		_, err := s.PutObject("b", k, b, "application/octet-stream", nil)
		mustOK(t, err)
		want[k] = b
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 1024, 1, false
	_, err = compactStore(dir, opt)
	mustOK(t, err)
	return dir, want
}

func TestMA5032WideReaderAndRetire(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir, want := buildWideMA5032(t)
	s := b4OpenMaint(t, dir)
	defer s.Close()
	if pending, _ := s.retire.pending(); pending != 0 {
		t.Fatalf("fixture started with pending retirements: %d", pending)
	}
	old := s.packSnap()
	if len(old.packs) < 4096 {
		t.Fatalf("genuine pack inventory below wide threshold: %d", len(old.packs))
	}
	rootKey := "wide/0000"
	oldData := want[rootKey]
	_, man, err := s.HeadObject("b", rootKey)
	mustOK(t, err)
	done := s.beginRead()
	ended := false
	defer func() {
		if !ended {
			done()
		}
	}()
	retire := map[string]packInfo{}
	for i := range 64 {
		key := fmt.Sprintf("wide/%04d", i)
		sums := fb03Chunks(t, s, "b", key)
		if len(sums) != 1 {
			t.Fatalf("wide holdout wants a one-record package for %q", key)
		}
		loc, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatalf("no packed chunk for %s", key)
		}
		p := old.packs[loc.pack]
		retire[p.id] = p
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	if len(retire) != 64 {
		t.Fatalf("expected 64 independent retirements: %d", len(retire))
	}
	b4Prune(t, s)
	opt := b4Opts()
	opt.RecompressRaw = false
	opt.Wait = 300 * time.Millisecond
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.Deferred == "" || rep.PendingPacks < 64 || s.packSnap() == old || rep.PacksWritten != 0 {
		t.Fatalf("wide physical removal should wait for the old reader after logical swap: %+v", rep)
	}
	body, err := s.readManifestRangeWith(old, man)
	mustOK(t, err)
	if !bytes.Equal(body, oldData) {
		t.Fatal("old locator lost its real retired body")
	}
	for _, p := range retire {
		if _, err := os.Stat(p.path); err != nil {
			t.Fatalf("old reader's file vanished: %v", err)
		}
	}
	done()
	ended = true
	rep, err = s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.PendingPacks != 0 || rep.PacksRetired < 64 || rep.PacksWritten != 0 {
		t.Fatalf("deferred retirement did not converge exactly: %+v", rep)
	}
	for _, p := range retire {
		if _, err := os.Stat(p.path); !os.IsNotExist(err) {
			t.Fatalf("retired path remained: %v", err)
		}
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	verify, err := s.Verify(true)
	mustOK(t, err)
	if !verify.OK() {
		t.Fatalf("wide deep check: %+v", verify.Issues)
	}
	server, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(server)
	defer ts.Close()
	n := 0
	for i, k := range slices.Sorted(maps.Keys(want)) {
		if i%17 != 0 {
			continue
		}
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, err)
		if resp.StatusCode != http.StatusOK || !bytes.Equal(b, want[k]) {
			t.Fatalf("signed surviving body failed: %s", k)
		}
		n++
	}
	dead := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+rootKey, nil, nil)
	dead.Body.Close()
	if dead.StatusCode != http.StatusNotFound {
		t.Fatalf("signed deletion was not respected: %d", dead.StatusCode)
	}
	t.Logf("MA5032 packs=%d retired=%d dead_files_absent=%d signed_survivors=%d all_live_deep_verified=%d", len(old.packs), rep.PacksRetired, len(retire), n, len(want))
}
