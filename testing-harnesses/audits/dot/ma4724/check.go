package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"testing"
)

func TestMA4724SignedScratchMixedPack(t *testing.T) {
	srv, _, cfg, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	s := srv.store
	bodyA := bytes.Repeat([]byte("deterministic compressible seed."), 6000)
	bodyB := df121Rand(351, 128<<10)
	ab := [][]byte{bodyA, bodyB}
	comp := newPackCompressor()
	builder, e := s.newPackBuilder(tierWarm, nil, 2)
	if e != nil {
		t.Fatal(e)
	}
	refs := make([]chunkRef, 2)
	for i, p := range ab {
		sha := sha256.Sum256(p)
		stored, codec := p, packCodecRaw
		if i == 0 {
			stored, codec = comp.encode(p)
			if codec == packCodecRaw {
				t.Fatal("missing compressed control")
			}
		}
		builder.addEncoded(sha, len(p), stored, codec)
		refs[i] = chunkRef{SHA256: hex.EncodeToString(sha[:]), Length: int64(len(p))}
	}
	path, entries, e := builder.Finish()
	if e != nil || len(entries) != 2 {
		t.Fatalf("pack %v: %v", entries, e)
	}
	if _, e = s.publishPack(tierWarm, path, entries); e != nil {
		t.Fatal(e)
	}
	bodies := map[string][]byte{}
	for i, seq := range [][]int{{0, 1, 0}, {1, 0, 1, 0}} {
		k := fmt.Sprintf("key%d", i)
		var body []byte
		var links []chunkRef
		for _, j := range seq {
			body = append(body, ab[j]...)
			links = append(links, refs[j])
		}
		m := md5.Sum(body)
		man := buildManifestV1FromRefs(links, int64(len(body)), sha256.Sum256(body), hex.EncodeToString(m[:]), "application/octet-stream", nil)
		if _, _, e = s.publish(publicationIntent{bucket: "src", key: k, man: man}); e != nil {
			t.Fatal(e)
		}
		bodies[k] = body
	}
	ns, e := replicateNamespace(namespaceReplicateConfig{Source: cfg("src"), Dest: cfg("dst"), DestMustBeAbsent: true})
	if e != nil || ns.Replicated != 2 || ns.Failed != 0 {
		t.Fatalf("fork %+v %v", ns, e)
	}
	c := cfg("dst")
	signer := testSigner{accessKey: c.Creds.AccessKeyID, secretKey: c.Creds.SecretAccessKey, region: c.Region}
	for k, want := range bodies {
		status, got := doSyncRequest(t, c.HTTPClient, c.Endpoint, signer, http.MethodGet, "/dst/"+k, nil)
		if status != 200 || !bytes.Equal(want, got) {
			t.Fatal("signed borrowed-buffer readback differs", k, status, len(got))
		}
	}
}
