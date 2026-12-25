package main

import (
"bytes"
"context"
"errors"
"fmt"
"maps"
"math/rand/v2"
"net/http"
"net/http/httptest"
"os"
"path/filepath"
"sync"
"testing"
"time"
)

func df182Small(t testing.TB) {
	a, b, c, d, e := snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys
	snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys = 4, 100, 500, 2000, 64
	t.Cleanup(func() { snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys = a, b, c, d, e })
}

func df182Raw(t testing.TB, s *Store, id string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.root, "snapshots", id+".snap"))
	mustOKTB(t, err)
	if string(b[:4]) != "ZSCR" {
		return nil
	}
	return b
}

func df182Snap(t testing.TB, s *Store, bucket, prefix string) snapshotSummary {
	t.Helper()
	sum, err := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, SourcePrefix: prefix}, s.publishSnapshotData)
	mustOKTB(t, err)
	return sum
}

func df182Have(t testing.TB, s *Store, id string) map[string]string {
	t.Helper()
	d, err := s.readSnapshot(id)
	mustOKTB(t, err)
	out := map[string]string{}
	for i := range d.Entries {
		f, err := (&SnapshotView{s: s}).open(&d.Entries[i])
		mustOKTB(t, err)
		b := make([]byte, f.Size)
		if f.Size > 0 {
			_, err = f.ReadAt(b, 0)
			mustOKTB(t, err)
		}
		out[d.Entries[i].Key] = string(b)
	}
	return out
}

func df182Pair(t *testing.T) (a, b *Store, ca, cb syncClientConfig, between *func(r *http.Request) bool) {
	a, b = b4OpenMaint(t, t.TempDir()), b4OpenMaint(t, t.TempDir())
	t.Cleanup(func() { a.Close(); b.Close() })
	ca = df145Serve(t, a)
	srv, signer := newTestServerAndSignerFor(t, b)
	between = new(func(r *http.Request) bool)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f := *between; f != nil && f(r) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	cb = ca
	cb.Endpoint, cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	return a, b, ca, cb, between
}

func TestDF182Transfer(t *testing.T) {
	df182Small(t)
	a, b, ca, cb, between := df182Pair(t)
	mustOK(t, a.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(182, 2))
	put := func(k string, n int) {
		_, err := a.PutObject("b", k, genRandomBytes(rng.Int64(), n), "text/plain", nil)
		mustOK(t, err)
	}
	for i := range 300 {
		put(fmt.Sprintf("p/k%04d", i), 200+i)
	}
	put("p/large", 700_000)
	send := func(id string) (RootTransferResult, error) {
		return transferRoot(rootTransferConfig{Source: ca, Dest: cb, Snapshot: true, ID: id, Workers: 3})
	}
	same := func(id string) {
		t.Helper()
		if w := df182Have(t, a, id); !maps.Equal(df182Have(t, b, id), w) || len(w) < 300 {
			t.Fatal("the snapshot differs at the destination")
		}
		_, x, err := a.readSnapshotFrame(id)
		mustOK(t, err)
		if _, y, err := b.readSnapshotFrame(id); err != nil || !bytes.Equal(x, y) {
			t.Fatalf("the descriptor differs: %v", err)
		}
	}
	// Requests fail for good and what was sent is collected, until one attempt after the other has brought everything.
	first := df182Snap(t, a, "b", "p")
	var mu sync.Mutex
	n := 0
	for try := 0; ; try++ {
		*between = func(r *http.Request) bool {
			mu.Lock()
			n++
			bad, sweep := n > 3 && rng.IntN(5) == 0, rng.IntN(6) == 0
			mu.Unlock()
			if sweep {
				_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true})
				if err != nil {
					t.Error(err)
				}
			}
			return bad
		}
		res, err := send(first.SnapshotID)
		if err == nil {
			if !res.Catalog || res.Commitment != first.Commitment || res.Status != "imported" {
				t.Fatalf("sent: %+v", res)
			}
			break
		}
		if _, err := b.readSnapshot(first.SnapshotID); !errors.Is(err, errNoSuchSnapshot) {
			t.Fatalf("an incomplete snapshot is there: %v", err)
		}
		if try > 200 {
			t.Fatal(err)
		}
	}
	*between = nil
	same(first.SnapshotID)
	if res, err := send(first.SnapshotID); err != nil || res.Status != "present" || res.Chunks != 0 || res.Manifests != 0 {
		t.Fatalf("again: %+v %v", res, err)
	}
	// The next generation: three rows of it.
	put("p/k0007", 100)
	put("p/k0150", 100)
	put("p/new", 100)
	mustOK(t, a.DeleteObject("b", "p/k0200"))
	second := df182Snap(t, a, "b", "p")
	res, err := send(second.SnapshotID)
	if err != nil || res.Manifests != 3 || res.Bytes > 12_000 || res.Chunks > 20 {
		t.Fatalf("the second generation: %+v %v", res, err)
	}
	same(second.SnapshotID)
	// The base of the destination goes, the snapshot stays.
	mustOK(t, b.deleteSnapshot(first.SnapshotID))
	_, err = b.maintainOnline(context.Background(), MaintOptions{GC: true})
	mustOK(t, err)
	same(second.SnapshotID)
	if vr, err := b.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}

	// Refused: another root under a present ID, a catalog whose rows contradict the manifests or whose counts are wrong.
	c, err := a.snapCatalogAt(second.SnapshotID)
	mustOK(t, err)
	x := *c
	x.created = x.created.Add(1)
	x.seal()
	if _, err := b.SnapshotImportCatalog(x.raw); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("another snapshot under the ID: %v", err)
	}
	x.id, x.objects = newUUIDv7(), x.objects+1
	x.seal()
	if _, err := b.SnapshotImportCatalog(x.raw); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("wrong counts: %v", err)
	}
	d, err := b.readSnapshot(second.SnapshotID)
	mustOK(t, err)
	d.SnapshotID = newUUIDv7()
	d.Entries[4].Size++
	_, lie, err := b.snapshotForm(d, nil)
	mustOK(t, err)
	if _, err := b.SnapshotImportCatalog(lie.raw); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a row that contradicts its manifest: %v", err)
	}

	// A destination that keeps to descriptors.
	b.writeSnapCatalogs = false
	put("p/more", 50)
	third := df182Snap(t, a, "b", "p")
	if res, err := send(third.SnapshotID); err != nil || res.Catalog || res.Status != "imported" || df182Raw(t, b, third.SnapshotID) != nil {
		t.Fatalf("as a descriptor: %+v %v", res, err)
	}
	same(third.SnapshotID)
	b.writeSnapCatalogs = true
	if res, err := send(third.SnapshotID); err != nil || res.Status != "present" {
		t.Fatalf("present as a descriptor: %+v %v", res, err)
	}
	if vr, err := b.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}

