package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
)

// ---- DF121: ordered namespace batches for fork and snapshot restore -------------------------------------------------
//
// Fork (replicate -recursive with DestMustBeAbsent) and snapshot restore within one store send their entries in listing
// order through nativeBatchNamespace. These tests compare every observable of a run with the per-entry path
// (nsBatchWidth = 0): the run's result and failure texts, and each destination key's content, manifest identity,
// current version and archived history.

// df121State is what a run leaves in one bucket, without the fields every publication makes anew.
type df121State map[string]string

func df121Snapshot(t *testing.T, srv *Server, bucket string) df121State {
	t.Helper()
	out := df121State{}
	page, err := srv.store.ListObjectsV2(bucket, "", "", "", 100000)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range page.contents {
		entry, body, err := srv.store.GetObject(bucket, e.key)
		if err != nil {
			t.Fatal(err)
		}
		man := mustManifestFor(t, srv.store, entry)
		var chunks []string
		for _, c := range man.Chunks {
			chunks = append(chunks, c.SHA256[:12])
		}
		hist, _, err := srv.store.ListVersions(bucket, e.key)
		if err != nil {
			t.Fatal(err)
		}
		var h []string
		for _, v := range hist {
			h = append(h, fmt.Sprintf("%s/%d/%s/%s", v.reason, v.size, v.etag, v.contentType))
		}
		out[e.key] = fmt.Sprintf("body=%x len=%d sha=%s etag=%s ct=%q md=%v verified=%v chunks=%v versions=%v",
			sha256Short(body), man.TotalLength, man.ObjectSHA256, man.ETag, man.ContentType, man.Metadata, man.VerifiedIngest, chunks, h)
	}
	return out
}

func sha256Short(b []byte) []byte { s := sha256.Sum256(b); return s[:8] }

// df121Result is a run's result as a caller sees it.
func df121Result(r nsReplicateResult) string {
	var f []string
	for _, x := range r.Failures {
		f = append(f, fmt.Sprintf("%s->%s: %v", x.Key, x.Dest, x.Err))
	}
	sort.Strings(f)
	return fmt.Sprintf("discovered=%d replicated=%d failed=%d stats=%+v failures=%q", r.Discovered, r.Replicated, r.Failed, r.Stats, f)
}

func df121Rand(seed uint64, n int) []byte {
	rng := rand.New(rand.NewPCG(seed, 121))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return b
}

// df121ForkFixture fills src and dst: inline and multi-chunk objects, shared chunks, an empty object, odd keys, and
// destinations that are equivalent, different, different only in metadata, and of unknown identity.
func df121ForkFixture(t *testing.T, srv *Server) {
	t.Helper()
	put := func(bucket, key string, body []byte, ct string, md map[string]string) {
		if _, err := srv.store.PutObject(bucket, key, body, ct, md); err != nil {
			t.Fatal(err)
		}
	}
	big := df121Rand(1, 3<<20)
	put("src", "a.txt", []byte("alpha"), "text/plain; charset=utf-8", map[string]string{"owner": "alice"})
	put("src", "big.bin", big, "", nil)
	put("src", "share/1", append(bytes.Clone(big[:2<<20]), "one"...), "", nil)
	put("src", "share/2", append(bytes.Clone(big[:2<<20]), "two"...), "", nil)
	put("src", "empty", nil, "", nil)
	put("src", "weird key/ü%#?  //x", []byte("weird"), "", nil)
	put("src", "eq.bin", []byte("same bytes"), "", nil)
	put("dst", "eq.bin", []byte("same bytes"), "", nil)
	put("src", "diff.bin", []byte("source"), "", nil)
	put("dst", "diff.bin", []byte("destination"), "", nil)
	put("src", "meta.bin", []byte("same bytes"), "", map[string]string{"k": "v"})
	put("dst", "meta.bin", []byte("same bytes"), "", nil)
	put("src", "unknown.bin", []byte("unknown identity"), "", nil)
	put("src", "unknown-diff.bin", []byte("unknown identity, source"), "", nil)
	for _, k := range []string{"unknown.bin", "unknown-diff.bin"} {
		put("dst", k, []byte("unknown identity"), "", nil)
		entry, _, err := srv.store.GetObject("dst", k)
		if err != nil {
			t.Fatal(err)
		}
		man := mustManifestFor(t, srv.store, entry)
		sha, _ := decodeHexSHA256(man.ObjectSHA256)
		legacy := buildManifestV1FromRefs(man.Chunks, man.TotalLength, sha, man.ETag, man.ContentType, nil)
		legacy.ObjectSHA256 = ""
		if _, _, err := srv.store.publish(publicationIntent{bucket: "dst", key: k, man: legacy}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 300 { // more than two batches of the default width
		put("src", fmt.Sprintf("many/%04d", i), []byte(fmt.Sprintf("object %d", i)), "", nil)
	}
}

// df121Fork runs one fork of src into dst on a fresh store at the given width.
func df121Fork(t *testing.T, width int, ifUnchanged bool, srcPrefix, dstPrefix string) (string, df121State) {
	t.Helper()
	defer func(w int) { nsBatchWidth = w }(nsBatchWidth)
	nsBatchWidth = width
	srv, _, cfgFor, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	df121ForkFixture(t, srv)
	result, err := replicateNamespace(namespaceReplicateConfig{Source: cfgFor("src"), SourcePrefix: srcPrefix, Dest: cfgFor("dst"),
		DestPrefix: dstPrefix, DestMustBeAbsent: true, IfUnchanged: ifUnchanged})
	if err != nil {
		t.Fatal(err)
	}
	return df121Result(result), df121Snapshot(t, srv, "dst")
}

func df121Compare(t *testing.T, what string, wantR, gotR string, want, got df121State) {
	t.Helper()
	if wantR != gotR {
		t.Errorf("%s result:\n per-entry %s\n batched   %s", what, wantR, gotR)
	}
	for k := range want {
		if want[k] != got[k] {
			t.Errorf("%s %q:\n per-entry %s\n batched   %s", what, k, want[k], got[k])
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s %q only batched: %s", what, k, got[k])
		}
	}
}

func TestDF121ForkDifferential(t *testing.T) {
	for _, tc := range []struct {
		name               string
		ifUnchanged        bool
		srcPrefix, dstPref string
	}{{"whole", false, "", ""}, {"if-unchanged", true, "", ""}, {"prefixed", false, "many", "copy"}} {
		t.Run(tc.name, func(t *testing.T) {
			wantR, want := df121Fork(t, 0, tc.ifUnchanged, tc.srcPrefix, tc.dstPref)
			t.Log(wantR)
			for _, w := range []int{1, 7, 128} {
				gotR, got := df121Fork(t, w, tc.ifUnchanged, tc.srcPrefix, tc.dstPref)
				df121Compare(t, fmt.Sprintf("width %d", w), wantR, gotR, want, got)
			}
			if !strings.Contains(wantR, "failed=") {
				t.Fatal(wantR)
			}
		})
	}
}
