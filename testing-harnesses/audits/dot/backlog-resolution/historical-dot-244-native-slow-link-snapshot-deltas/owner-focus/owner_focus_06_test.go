package main

import (
"bytes"
"encoding/binary"
"errors"
"fmt"
"math/rand/v2"
"net/http"
"net/http/httptest"
"os"
"path/filepath"
"slices"
"strings"
"sync/atomic"
"testing"
)

type df181Pair struct {
	a, b   *Store
	ca, cb syncClientConfig
	block  func(r *http.Request) bool
	seen   []string
	up     int64
}

func df181Servers(t *testing.T, a, b *Store) *df181Pair {
	t.Helper()
	p := &df181Pair{a: a, b: b, ca: df145Serve(t, a)}
	srv, signer := newTestServerAndSignerFor(t, b)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p.block != nil && p.block(r) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		atomic.AddInt64(&p.up, max(0, r.ContentLength))
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	p.cb = p.ca
	p.cb.Endpoint, p.cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	return p
}

func df181Same(t *testing.T, a, b *Store, id string) {
	t.Helper()
	_, x, err := a.readSnapshotFrame(id)
	mustOK(t, err)
	d, y, err := b.readSnapshotFrame(id)
	mustOK(t, err)
	if !bytes.Equal(x, y) {
		t.Fatal("another descriptor")
	}
	v := &SnapshotView{s: b, d: d}
	for i := range d.Entries {
		if !v.proves(&d.Entries[i]) {
			t.Fatalf("%q does not come out right", d.Entries[i].Key)
		}
	}
}

func TestDF181SnapshotTransfer(t *testing.T) {
	t.Setenv("ZEROS3_SNAPSHOT_CATALOGS", "off") // descriptors; catalogs go by their nodes: TestDF183CatalogTransfer
	rng := rand.New(rand.NewPCG(181, 2))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	mustOK(t, a.CreateBucket("b"))
	put := func(k string, v []byte) {
		_, err := a.PutObject("b", k, v, "text/x", map[string]string{"k": k})
		mustOK(t, err)
	}
	content := map[string][]byte{"long": df150Bytes(rng, 12<<20)}
	for i := range 200 {
		content[fmt.Sprintf("d%d/%03d", i%7, i)] = df150Bytes(rng, 200+rng.IntN(3000))
	}
	write := func() {
		for k, v := range content {
			put(k, v)
		}
	}
	write()
	send := func(id, since string) RootTransferResult {
		t.Helper()
		p.up = 0
		res, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Since: since, Workers: 2})
		mustOK(t, err)
		if res.Status != "imported" {
			t.Fatalf("%+v", res)
		}
		df181Same(t, a, b, id)
		return res
	}
	s0 := df140Snap(t, a, "b")
	if r := send(s0, ""); r.Since != "" || r.Manifests != 201 {
		t.Fatalf("%+v", r)
	}
	if l, err := os.ReadDir(filepath.Join(b.root, "manifests")); err != nil || len(l) > 1 {
		t.Fatalf("%d manifests are files of their own (%v)", len(l), err)
	}

	batch := snapManifestBatch
	defer func() { snapManifestBatch = batch }()
	snapManifestBatch = 20 << 10
	write() // the same content under new manifests
	content["d1/new"] = df150Bytes(rng, 4000)
	put("d1/new", content["d1/new"])
	s1 := df140Snap(t, a, "b")
	r := send(s1, "")
	if r.Since != s0 || r.Manifests != 202 || r.Bytes < 4000 || r.Bytes > 5000 || p.up > 50_000 {
		t.Fatalf("%+v, %d bytes up", r, p.up)
	}
	snapManifestBatch = batch
	put("d2/002", []byte("edited"))
	long := slices.Insert(slices.Clone(content["long"]), 4<<20, []byte("in the middle")...)
	put("long", long)
	mustOK(t, a.DeleteObject("b", "d3/003"))
	s2 := df140Snap(t, a, "b")
	if r = send(s2, ""); r.Since != s1 || r.Manifests != 2 || p.up-r.Bytes > 12_000 {
		t.Fatalf("%+v, %d bytes up", r, p.up)
	}
	if r, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: s2, Workers: 1}); err != nil || r.Status != "present" {
		t.Fatalf("%+v %v", r, err)
	}

	// Messages that are not what they say. Many small edits cannot stand for more than one message holds.
	msg := func(n int, rec ...byte) []byte {
		out := append([]byte(snapManMagic), 0, byte(n))
		for range n {
			out = append(out, rec...)
		}
		return out
	}
	huge := binary.AppendUvarint(nil, 60<<20)
	for i, m := range [][]byte{nil, []byte("ZSSM"), msg(1, 0, 2, '{', '}'), msg(1, 0, 9, 'x'), msg(1, 1, 3, 4, 0, 0), msg(1, 255), msg(9, append([]byte{1, byte(len(huge))}, huge...)...)} {
		if _, err := b.snapshotImportDiff("manifests", s2, m); !errors.Is(err, errVolumeArgument) || i == 6 && !strings.Contains(err.Error(), "too many") {
			t.Fatalf("message %d: %v", i, err)
		}
	}

	// The named snapshot is gone at the source, or at the destination: another one, or the whole.
	put("d4/004", []byte("again"))
	s3 := df140Snap(t, a, "b")
	mustOK(t, a.deleteSnapshot(s1))
	if r = send(s3, s1); r.Since != s2 {
		t.Fatalf("%+v", r)
	}
	put("d4/004", []byte("and again"))
	s4 := df140Snap(t, a, "b")
	mustOK(t, b.deleteSnapshot(s0))
	if r = send(s4, s0); r.Since != "" {
		t.Fatalf("%+v", r)
	}
	// Every step of a difference refused in turn.
	for i, part := range []string{"import=manifests&since", "import=snapshot&since", "/snapshot/list"} {
		put("d5/005", fmt.Appendf(nil, "round %d", i))
		id := df140Snap(t, a, "b")
		hit := 0
		p.block = func(r *http.Request) bool {
			if strings.Contains(r.RequestURI, part) {
				hit++
				return true
			}
			return false
		}
		r = send(id, "")
		if p.block = nil; r.Since != "" || hit == 0 {
			t.Fatalf("%s: %+v", part, r)
		}
	}
	// A server from before.
	put("d5/005", []byte("old"))
	id := df140Snap(t, a, "b")
	sd, err := discoverZeroS3Sync(p.ca)
	mustOK(t, err)
	dd := sd
	dd.Replica = 0
	if r, err := transferSnapshot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Workers: 1}, sd, dd); err != nil || r.Status != "imported" || r.Since != "" {
		t.Fatalf("%+v %v", r, err)
	}
	df181Same(t, a, b, id)

	// The destination's older snapshot is under the same ID, but another one.
	put("d6/006", []byte("x"))
	id = df140Snap(t, a, "b")
	d, _, err := a.readSnapshotFrame(id)
	mustOK(t, err)
	d.SnapshotID, d.Entries = newUUIDv7(), slices.Clone(d.Entries)
	mustOK(t, a.publishSnapshot(d))
	d.Entries = d.Entries[1:]
	keep := d.SnapshotID
	mustOK(t, b.publishSnapshot(d))
	if r = send(id, keep); r.Since != "" {
		t.Fatalf("%+v", r)
	}
	mustOK(t, b.deleteSnapshot(keep))
	df145Verify(t, b)
}

