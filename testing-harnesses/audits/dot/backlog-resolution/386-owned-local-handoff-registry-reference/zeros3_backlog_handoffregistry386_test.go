package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type hr386Record struct {
	Store, Seal, State, Instance string
	Epoch                        uint64
}

func TestBacklogHandoffRegistry386(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	cldr, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "source")
	s, e := OpenStore(src)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	want := map[string][]byte{"a": cldr[1<<20 : 2<<20], "b": elf[1<<20 : 5<<20]}
	for k, b := range want {
		release := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			release()
			t.Fatal(e)
		}
		_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		release()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = HandoffSeal(src); e != nil {
		t.Fatal(e)
	}
	seal, e := readHandoff(src)
	if e != nil || seal == nil || seal.State != handoffSealed {
		t.Fatal(e)
	}
	dests := []string{filepath.Join(dir, "candidate-a"), filepath.Join(dir, "candidate-b")}
	instances := make([]string, 2)
	for i, d := range dests {
		if _, e = HandoffMove(src, d, true); e != nil {
			t.Fatal("actual native prepared stage", e)
		}
		h, e := readHandoff(d + handoffStageSuffix)
		if e != nil || h == nil || h.State != handoffStaged {
			t.Fatal(e)
		}
		instances[i] = h.Instance
	}
	// Entirely owned test registry using existing native S3 conditional writes.
	reg, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer reg.Close()
	if e = reg.CreateBucket("registry"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{"local-owned-registry-test", "synthetic-test-only-secret"}
	ts := httptest.NewServer(NewServer(reg, creds, "us-east-1"))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	key := "/registry/owner"
	encode := func(r hr386Record) []byte {
		b, e := json.Marshal(r)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	initial := hr386Record{Store: seal.StoreID, Seal: seal.ID, State: "sealed", Epoch: seal.Epoch}
	rsp, _, e := cfg.signAndDo(ctx, "PUT", key, encode(initial), map[string]string{"If-None-Match": "*"})
	if e != nil || rsp.StatusCode != 200 {
		t.Fatal("initialize registry", e)
	}
	rsp, b, e := cfg.signAndDo(ctx, "GET", key, nil, nil)
	if e != nil || rsp.StatusCode != 200 || !bytes.Equal(b, encode(initial)) {
		t.Fatal("registry exact", e)
	}
	previous := rsp.Header.Get("ETag")
	if previous == "" {
		t.Fatal("conditional identity")
	}
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	errs := make([]error, 2)
	claims := make([]hr386Record, 2)
	start := make(chan struct{})
	for i := range dests {
		claims[i] = hr386Record{Store: seal.StoreID, Seal: seal.ID, State: "claimed", Epoch: seal.Epoch + 1, Instance: instances[i]}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			r, _, e := cfg.signAndDo(ctx, "PUT", key, encode(claims[i]), map[string]string{"If-Match": previous})
			errs[i] = e
			if e == nil {
				statuses[i] = r.StatusCode
			}
		}(i)
	}
	close(start)
	wg.Wait()
	winner := -1
	for i, st := range statuses {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		if st == 200 {
			if winner != -1 {
				t.Fatal("multiple successful registry claims")
			}
			winner = i
		} else if st != 412 {
			t.Fatal("unexpected registry outcome", st)
		}
	}
	if winner < 0 {
		t.Fatal("no registry winner")
	}
	loser := 1 - winner
	// Read back the exact claim: this is also how a claimant resolves an
	// unknown/lost successful reply, without replaying the handoff.
	rsp, b, e = cfg.signAndDo(ctx, "GET", key, nil, nil)
	if e != nil || rsp.StatusCode != 200 || !bytes.Equal(b, encode(claims[winner])) {
		t.Fatal("winning claim receipt", e)
	}
	claimETag := rsp.Header.Get("ETag")
	// Only the chosen staging instance follows the ordinary native move.
	h, e := readHandoff(dests[winner] + handoffStageSuffix)
	if e != nil || h.Instance != claims[winner].Instance {
		t.Fatal("claim binds actual staged instance", e)
	}
	moved, e := HandoffMove(src, dests[winner], false)
	if e != nil {
		t.Fatal("native move after registry claim", e)
	}
	if moved.Epoch != seal.Epoch+1 {
		t.Fatal("native epoch", moved.Epoch)
	}
	owner := claims[winner]
	owner.State = "owner"
	rsp, _, e = cfg.signAndDo(ctx, "PUT", key, encode(owner), map[string]string{"If-Match": claimETag})
	if e != nil || rsp.StatusCode != 200 {
		t.Fatal("publish owner record", e)
	}
	rsp, b, e = cfg.signAndDo(ctx, "GET", key, nil, nil)
	if e != nil || rsp.StatusCode != 200 || !bytes.Equal(b, encode(owner)) {
		t.Fatal("owner record", e)
	}
	dst, e := OpenStore(dests[winner])
	if e != nil {
		t.Fatal(e)
	}
	for k, want := range want {
		_, m, e := dst.headServed("b", k)
		if e != nil {
			t.Fatal(e)
		}
		got, e := dst.readServedRange(m, 0, int64(len(want)))
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("native destination bytes", e)
		}
	}
	vr, e := dst.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	if e = dst.Close(); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{src, dests[loser] + handoffStageSuffix} {
		if q, e := OpenStore(p); e == nil {
			q.Close()
			t.Fatal("native gate failed to retain single writable owner")
		}
	}
	t.Logf("actual_registry_claims=%d successful=1 refused=1 actual_native_move_and_full_deep=true exact_owner_receipt=true", len(claims))
}
