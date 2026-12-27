package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df220Artifact is a manifest about subject (OCI 1.1): an empty configuration, one blob, an artifact type and annotations.
func df220Artifact(t *testing.T, r *df198Reg, repo string, subject []byte, artifactType string, payload []byte, note string) []byte {
	t.Helper()
	empty := []byte("{}")
	r.blob(repo, empty)
	r.blob(repo, payload)
	type desc = map[string]any
	m := desc{"schemaVersion": 2, "mediaType": ociImageType,
		"config": desc{"mediaType": "application/vnd.oci.empty.v1+json", "digest": df198Sum(empty), "size": 2},
		"layers": []desc{{"mediaType": "application/octet-stream", "digest": df198Sum(payload), "size": len(payload)}}}
	if artifactType != "" {
		m["artifactType"] = artifactType
	}
	if note != "" {
		m["annotations"] = map[string]string{"org.example.note": note}
	}
	if subject != nil {
		m["subject"] = desc{"mediaType": ociImageType, "digest": df198Sum(subject), "size": len(subject)}
	}
	body, _ := json.Marshal(m)
	h, _ := r.want(201, "PUT", "/v2/"+repo+"/manifests/"+df198Sum(body), body, "Content-Type", ociImageType)
	if subject != nil && h.Get("OCI-Subject") != df198Sum(subject) {
		t.Fatalf("OCI-Subject: %q", h.Get("OCI-Subject"))
	}
	return body
}

func df220Referrers(t *testing.T, r *df198Reg, repo string, subject []byte, query string) (got []ociDesc, filtered string) {
	t.Helper()
	h, body := r.want(200, "GET", "/v2/"+repo+"/referrers/"+df198Sum(subject)+query, nil)
	var ix struct {
		SchemaVersion int       `json:"schemaVersion"`
		MediaType     string    `json:"mediaType"`
		Manifests     []ociDesc `json:"manifests"`
	}
	if err := json.Unmarshal(body, &ix); err != nil || ix.SchemaVersion != 2 || ix.MediaType != ociIndexType || h.Get("Content-Type") != ociIndexType || ix.Manifests == nil {
		t.Fatalf("referrers: %v %s", err, body)
	}
	return ix.Manifests, h.Get("OCI-Filters-Applied")
}

// TestDF220Referrers: manifests with a subject are found by the referrers API with their exact descriptors, filtered by artifact type,
// kept by prune as long as their subject stays, and go with it; a referrer of what never came stays where only that matters.
func TestDF220Referrers(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(31, 20)
	one := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	two := df198Make(t, df198Tar(t, time.Unix(2, 0), names[3:], files))
	r.push("app", "v1", one)
	r.push("app", "v2", two)

	sig := df220Artifact(t, r, "app", one.manifest, "application/vnd.example.signature", []byte("signature of one"), "s")
	sbom := df220Artifact(t, r, "app", one.manifest, "application/spdx+json", []byte(`{"spdxVersion":"SPDX-2.3"}`), "")
	plain := df220Artifact(t, r, "app", one.manifest, "", []byte("no artifact type"), "")
	ofSig := df220Artifact(t, r, "app", sig, "application/vnd.example.signature", []byte("countersignature"), "")
	never := df198Sum([]byte("never pushed"))
	dangling := df220Artifact(t, r, "app", []byte("never pushed"), "application/vnd.example.signature", []byte("early"), "")
	_ = dangling

	got, f := df220Referrers(t, r, "app", one.manifest, "")
	want := []ociDesc{
		{MediaType: ociImageType, Digest: df198Sum(sig), Size: int64(len(sig)), ArtifactType: "application/vnd.example.signature", Annotations: map[string]string{"org.example.note": "s"}},
		{MediaType: ociImageType, Digest: df198Sum(sbom), Size: int64(len(sbom)), ArtifactType: "application/spdx+json"},
		{MediaType: ociImageType, Digest: df198Sum(plain), Size: int64(len(plain)), ArtifactType: "application/vnd.oci.empty.v1+json"},
	}
	slices.SortFunc(want, func(a, b ociDesc) int { return strings.Compare(a.Digest, b.Digest) })
	if js, _ := json.Marshal(got); f != "" || !bytes.Equal(js, must(json.Marshal(want))) {
		t.Fatalf("referrers of one:\n%s\nwant\n%s", js, must(json.Marshal(want)))
	}
	if got, f := df220Referrers(t, r, "app", one.manifest, "?artifactType=application/spdx%2Bjson"); f != "artifactType" || len(got) != 1 || got[0].Digest != df198Sum(sbom) {
		t.Fatalf("filtered: %q %+v", f, got)
	}
	if got, _ := df220Referrers(t, r, "app", sig, ""); len(got) != 1 || got[0].Digest != df198Sum(ofSig) {
		t.Fatalf("referrers of the signature: %+v", got)
	}
	for _, repo := range []string{"other", "plain/app"} { // no 404 for the referrers API
		if got, _ := df220Referrers(t, r, repo, one.manifest, ""); len(got) != 0 && repo == "other" || repo == "plain/app" && len(got) != 3 {
			t.Fatalf("%s: %+v", repo, got)
		}
	}
	if got, _ := df220Referrers(t, r, "app", two.manifest, ""); len(got) != 0 {
		t.Fatalf("two: %+v", got)
	}
	r.want(400, "GET", "/v2/app/referrers/sha256:abc", nil)
	r.want(400, "GET", "/v2/app/referrers/"+df198Sum(sig)+"?artifactType=nonsense", nil)
	// The referrers themselves are manifests that any client reads by digest, byte for byte.
	for _, b := range [][]byte{sig, sbom, plain, ofSig} {
		if _, m := r.want(200, "GET", "/v2/app/manifests/"+df198Sum(b), nil); !bytes.Equal(m, b) {
			t.Fatal("a referrer differs")
		}
	}
	if res, err := r.c.verify(t.Context(), 0); err != nil || len(res.Bad)+len(res.Absent) > 0 {
		t.Fatalf("verify: %+v %v", res, err)
	}

	// prune drops what no tag leads to, but not referrers of what stays: the chain through the signature stays.
	untagged := df198Make(t, df198Tar(t, time.Unix(3, 0), names[:4], files))
	r.push("app", df198Sum(untagged.manifest), untagged)
	_, err := r.c.prune(t.Context())
	mustOK(t, err)
	r.want(404, "GET", "/v2/app/manifests/"+df198Sum(untagged.manifest), nil)
	if r.do("GET", "/v2/app/manifests/"+never, nil); r.has(ociBlobDir, []byte("early")) {
		t.Fatal("prune kept a referrer whose subject no tag leads to")
	}
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 3 {
		t.Fatalf("after prune: %+v", got)
	}
	if got, _ := df220Referrers(t, r, "app", sig, ""); len(got) != 1 {
		t.Fatalf("after prune, of the signature: %+v", got)
	}

	// A referrer of a manifest that is not there stays when something else goes.
	early := df220Artifact(t, r, "app", []byte("still not pushed"), "application/vnd.example.signature", []byte("early again"), "")
	// The tag moves on: one stays under its digest with its referrers; its removal takes them along, blobs included.
	r.push("app", "v1", two)
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 3 {
		t.Fatalf("after the tag moved: %+v", got)
	}
	r.want(202, "DELETE", "/v2/app/manifests/"+df198Sum(one.manifest), nil)
	for _, b := range [][]byte{sig, sbom, plain, ofSig} {
		r.want(404, "GET", "/v2/app/manifests/"+df198Sum(b), nil)
	}
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 0 {
		t.Fatalf("after the removal: %+v", got)
	}
	for _, b := range [][]byte{[]byte("signature of one"), []byte("countersignature"), sig} {
		if r.has(ociBlobDir, b) {
			t.Fatal("a blob of a removed referrer stays")
		}
	}
	if _, m := r.want(200, "GET", "/v2/app/manifests/"+df198Sum(early), nil); !bytes.Equal(m, early) || !r.has(ociBlobDir, []byte("{}")) {
		t.Fatal("a referrer of nothing that went")
	}
	r.exact("app", "v2", two)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// df220Client sends requests to a registry with a client and a credential of its own.
type df220Client struct {
	t          *testing.T
	base       string
	hc         *http.Client
	user, pass string
}

func (c *df220Client) do(method, path string, body []byte, kv ...string) (int, http.Header, []byte) {
	c.t.Helper()
	if !strings.HasPrefix(path, "http") {
		path = c.base + path
	}
	q, err := http.NewRequest(method, path, bytes.NewReader(body))
	mustOK(c.t, err)
	for i := 0; i < len(kv); i += 2 {
		q.Header.Set(kv[i], kv[i+1])
	}
	if c.user != "" {
		q.SetBasicAuth(c.user, c.pass)
	}
	resp, err := c.hc.Do(q)
	if err != nil {
		return -1, nil, []byte(err.Error())
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, data
}

func (c *df220Client) want(status int, method, path string, body []byte, kv ...string) (http.Header, []byte) {
	c.t.Helper()
	got, h, data := c.do(method, path, body, kv...)
	if got != status {
		c.t.Fatalf("%s %s: %d %.300s, want %d", method, path, got, data, status)
	}
	return h, data
}

// push sends an image as a client does: uploads in two parts, then the manifest.
func (c *df220Client) push(repo, ref string, blobs [][]byte, manifest []byte) {
	c.t.Helper()
	for _, b := range blobs {
		h, _ := c.want(202, "POST", "/v2/"+repo+"/blobs/uploads/", nil)
		at := h.Get("Location")
		for part := range slices.Chunk(b, len(b)/2+1) {
			h, _ = c.want(202, "PATCH", c.base+at, part)
			at = h.Get("Location")
		}
		c.want(201, "PUT", c.base+at+"?digest="+url.QueryEscape(df198Sum(b)), nil)
	}
	c.want(201, "PUT", "/v2/"+repo+"/manifests/"+ref, manifest, "Content-Type", ociImageType)
}

// TestDF220Served: the registry over TLS with the certificate and the rules of `zeros3 serve`, asking clients for the store's
// credential; pushes, pulls, manifests and referrers go through it as through the plain registry, which stays as it was.
func TestDF220Served(t *testing.T) {
	r := df198New(t)
	certPath, keyPath, certPEM := mustGenerateSelfSignedCert(t, t.TempDir())
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustOK(t, err)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- r.c.serveOn(ctx, l, ociServe{listen: l.Addr().String(), auth: true, cert: certPath, key: keyPath})
	}()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	creds := r.cfg.Peer.Creds
	c := &df220Client{t: t, base: "https://" + l.Addr().String(), hc: httpsClientTrusting(certPEM)}
	h, _ := c.want(401, "GET", "/v2/", nil)
	if h.Get("WWW-Authenticate") != `Basic realm="zeros3", charset="UTF-8"` {
		t.Fatalf("challenge: %q", h.Get("WWW-Authenticate"))
	}
	c.user, c.pass = creds.AccessKeyID, creds.SecretAccessKey+"x"
	c.want(401, "GET", "/v2/", nil)
	c.user = creds.AccessKeyID + "x"
	c.pass = creds.SecretAccessKey
	c.want(401, "GET", "/v2/app/tags/list", nil)
	c.user = creds.AccessKeyID
	c.want(200, "GET", "/v2/", nil)
	if st, _, _ := (&df220Client{t: t, base: "http://" + l.Addr().String(), hc: http.DefaultClient}).do("GET", "/v2/", nil); st == 200 {
		t.Fatal("plain HTTP on the TLS port")
	}

	names, files := df198Files(41, 30)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	c.push("app", "v1", append([][]byte{im.config}, im.layers...), im.manifest)
	h, m := c.want(200, "GET", "/v2/app/manifests/v1", nil)
	if !bytes.Equal(m, im.manifest) || h.Get("Docker-Content-Digest") != df198Sum(im.manifest) {
		t.Fatal("manifest over TLS")
	}
	c.want(200, "HEAD", "/v2/app/manifests/"+df198Sum(im.manifest), nil)
	for _, b := range append([][]byte{im.config}, im.layers...) {
		if _, got := c.want(200, "GET", "/v2/app/blobs/"+df198Sum(b), nil); !bytes.Equal(got, b) {
			t.Fatal("blob over TLS")
		}
	}
	sig := []byte("signature over TLS")
	empty := []byte("{}")
	type desc = map[string]any
	art, _ := json.Marshal(desc{"schemaVersion": 2, "mediaType": ociImageType, "artifactType": "application/vnd.example.sig",
		"config":  desc{"mediaType": "application/vnd.oci.empty.v1+json", "digest": df198Sum(empty), "size": 2},
		"layers":  []desc{{"mediaType": "application/octet-stream", "digest": df198Sum(sig), "size": len(sig)}},
		"subject": desc{"mediaType": ociImageType, "digest": df198Sum(im.manifest), "size": len(im.manifest)}})
	c.push("app", df198Sum(art), [][]byte{empty, sig}, art)
	_, body := c.want(200, "GET", "/v2/app/referrers/"+df198Sum(im.manifest), nil)
	if !bytes.Contains(body, []byte(df198Sum(art))) || !bytes.Contains(body, []byte("application/vnd.example.sig")) {
		t.Fatalf("referrers over TLS: %s", body)
	}
	c.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	c.want(404, "GET", "/v2/app/manifests/"+df198Sum(art), nil)

	// The plain registry of the same tree, as before: no credential, no TLS.
	r.push("app", "v2", im)
	r.exact("app", "v2", im)

	// Elsewhere than loopback only with a credential and TLS, or -public.
	for _, o := range []ociServe{{listen: "0.0.0.0:0"}, {listen: "0.0.0.0:0", auth: true}, {listen: "0.0.0.0:0", cert: certPath, key: keyPath}} {
		if err := r.c.serve(t.Context(), o); err == nil || !strings.Contains(err.Error(), "-auth and TLS") {
			t.Fatalf("%+v: %v", o, err)
		}
	}
	if msg := tlsPairError("oci serve", certPath, ""); !strings.Contains(msg, "must both be supplied together") {
		t.Fatal(msg)
	}
}

// TestDF220Owner: a registry that is an owner's. It is made below the owner's prefix and listed with its roots; requests of another
// owner do not find it; and below the prefix no answer says whether the store holds a chunk that the owner has not had, nor gives
// its bytes, nor lets a commit name it. A push, pull, referrer and removal work as for the store.
func TestDF220Owner(t *testing.T) {
	r := df198New(t)
	s := r.s
	for _, n := range []string{"team", "rival"} {
		_, err := s.ownCreate(OwnerRequest{Op: "create", Name: n})
		mustOK(t, err)
	}
	at := func(o string) syncClientConfig {
		x := r.cfg.Peer
		x.Endpoint += zeros3OwnerPrefix + o
		x.found = nil
		return x
	}
	resp, data, err := at("team").signAndDo(t.Context(), "POST", zeros3ImagesPath+"?create=1", nil, nil)
	mustOK(t, err)
	var made BuildCommit
	if resp.StatusCode != 200 || json.Unmarshal(data, &made) != nil {
		t.Fatalf("create: %d %s", resp.StatusCode, data)
	}
	if o := s.ownerOf("tree", made.Tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the registry made below the prefix is not the owner's")
	}
	team := &df198Reg{t: t, s: s, cfg: r.cfg}
	team.cfg.Tree, team.cfg.Owner, team.cfg.Dir = made.Tree, "team", t.TempDir()
	team.open()
	rival := team.cfg
	rival.Owner, rival.Dir = "rival", t.TempDir()
	rc, err := newOCIClient(rival)
	mustOK(t, err)
	if _, err := rc.index(t.Context(), 0); err == nil {
		t.Fatal("another owner reads the registry")
	}

	// The store holds content of the other registry; the owner learns nothing of it.
	names, files := df198Files(43, 60)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	r.push("store", "v1", im)
	r.settle()
	var secret chunkSum
	rd, err := s.FileTreeOpenReader(r.cfg.Tree, 0)
	mustOK(t, err)
	set, err := rd.ociDescribe([]string{ociPathOf(ociLayerDir, df198Sum(im.plain[0])) + ".tar"}, 0)
	rd.Close()
	mustOK(t, err)
	if len(set.files[0].chunks) == 0 {
		t.Fatalf("the layer has no chunks: %+v", set.files[0].how)
	}
	secret = set.files[0].chunks[len(set.files[0].chunks)/2]
	call := func(method, q string, m *ociSet) (*ociSet, int) {
		var body []byte
		if m != nil {
			body = m.encode()
		}
		resp, data, err := at("team").signAndDo(t.Context(), method, zeros3ImagesPath+"?tree="+made.Tree+q, body, nil)
		mustOK(t, err)
		if resp.StatusCode != 200 {
			return nil, resp.StatusCode
		}
		got, err := parseOCISet(data)
		mustOK(t, err)
		return got, 200
	}
	probe := &ociSet{files: []ociFile{{path: hex.EncodeToString(secret.sum[:]), sum: secret.sum, size: secret.n}}}
	if got, st := call("POST", "&lacks=1", probe); st != 200 || len(got.files) != 1 {
		t.Fatalf("an offer below the prefix tells what the store holds: %d %v", st, got)
	}
	if got, st := call("GET", "&chunk="+hex.EncodeToString(secret.sum[:]), nil); st != 200 || got.files[0].how != ociAbsent {
		t.Fatal("a chunk the owner never had is read by its digest")
	}
	steal := &ociSet{gen: 1, files: []ociFile{{path: "stolen", how: ociChunks, sum: secret.sum, size: secret.n,
		chunks: []chunkSum{secret}, pieces: []ociPiece{{0, 0, secret.n}}}}}
	hd, err := s.FileTreeOpenReader(made.Tree, 0)
	mustOK(t, err)
	steal.gen, steal.commit = hd.root.Gen, hd.root.commit
	hd.Close()
	res, err := s.ociCommitAs(made.Tree, steal, 1, true)
	mustOK(t, err)
	if res.Status != "missing" || len(res.Missing) != 1 {
		t.Fatalf("a commit below the prefix names a chunk the owner never had: %+v", res)
	}
	// For the store itself the same chunk is there.
	if got, _ := s.ociOffer(r.cfg.Tree, probe, false, false); len(got.files) != 0 {
		t.Fatal("the store lacks its own chunk")
	}

	// The owner's registry does what the store's does: sends the bytes it has, shares what it had.
	team.push("app", "v1", im)
	team.settle()
	team.exact("app", "v1", im)
	im2 := df198Make(t, df198Tar(t, time.Unix(2, 0), names, files))
	team.push("app", "v2", im2)
	sent := team.c.stats.SentBytes
	team.settle()
	if d := team.c.stats.SentBytes - sent; d > int64(len(im.plain[0]))/3 {
		t.Errorf("the conversion of the second release sent %d bytes of a layer of %d: what the owner had is not sent again", d, len(im.plain[0]))
	}
	team.exact("app", "v1", im)
	team.exact("app", "v2", im2)
	art := df220Artifact(t, team, "app", im2.manifest, "application/vnd.example.sig", []byte("owned signature"), "")
	if got, _ := df220Referrers(t, team, "app", im2.manifest, ""); len(got) != 1 || got[0].Digest != df198Sum(art) {
		t.Fatalf("referrers: %+v", got)
	}
	res2, err := team.c.verify(t.Context(), 0)
	mustOK(t, err)
	if len(res2.Bad)+len(res2.Absent) > 0 || res2.Rebuilt == 0 {
		t.Fatalf("verify: %+v", res2)
	}
	// Once the owner sent the chunk, it may name it.
	if got, st := call("POST", "&lacks=1", probe); st != 200 || len(got.files) != 0 {
		t.Fatalf("after the owner pushed the same content: %v", got)
	}
	team.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	team.want(202, "DELETE", "/v2/app/manifests/v2", nil)
	if got := team.files(); !slices.Equal(got, []string{"index.json", "oci-layout"}) {
		t.Fatalf("%v", got)
	}
	r.exact("store", "v1", im)
}

// TestDF220Layout: an index of two platforms with referrers, written as a layout of one platform or of all with referrers, and
// read back into another registry, byte for byte; what a layout leaves out is said, and an entry of a layout that refers to an
// image already in the repository goes there too.
func TestDF220Layout(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.Settle = true })
	names, files := df198Files(47, 30)
	amd, arm := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files)), df198Make(t, df198Tar(t, time.Unix(1, 0), names[2:], files))
	r.push("app", df198Sum(amd.manifest), amd)
	r.push("app", df198Sum(arm.manifest), arm)
	type desc = map[string]any
	ix, _ := json.Marshal(desc{"schemaVersion": 2, "mediaType": ociIndexType, "manifests": []desc{
		{"mediaType": ociImageType, "digest": df198Sum(amd.manifest), "size": len(amd.manifest), "platform": desc{"os": "linux", "architecture": "amd64"}},
		{"mediaType": ociImageType, "digest": df198Sum(arm.manifest), "size": len(arm.manifest), "platform": desc{"os": "linux", "architecture": "arm64", "variant": "v8"}}}})
	r.want(201, "PUT", "/v2/app/manifests/v1", ix, "Content-Type", ociIndexType)
	sig := df220Artifact(t, r, "app", ix, "application/vnd.example.sig", []byte("index signature"), "i")
	armSig := df220Artifact(t, r, "app", arm.manifest, "application/vnd.example.sig", []byte("arm signature"), "")
	ofSig := df220Artifact(t, r, "app", sig, "application/vnd.example.sig", []byte("countersignature"), "")
	r.settle()

	read := func(dir, digest string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, "blobs/sha256", strings.TrimPrefix(digest, "sha256:")))
		mustOK(t, err)
		return b
	}
	entries := func(dir string) []ociDesc {
		b, err := os.ReadFile(filepath.Join(dir, "index.json"))
		mustOK(t, err)
		var x struct{ Manifests []ociDesc }
		mustOK(t, json.Unmarshal(b, &x))
		return x.Manifests
	}
	// One platform: the layout names its manifest, the index stays beside it, the other platform is left out.
	one := t.TempDir()
	opt := ociPull{platform: &ociPlatformDesc{OS: "linux", Architecture: "arm64"}, referrers: true}
	digest, err := r.c.pullLayout(t.Context(), "app", "v1", one, &opt)
	mustOK(t, err)
	if e := entries(one); digest != df198Sum(arm.manifest) || e[0].Digest != digest || e[0].Annotations[ociIndexOf] != df198Sum(ix) || e[0].Annotations[ociRefName] != "v1" ||
		e[0].Platform == nil || e[0].Platform.Variant != "v8" || len(opt.left) != 1 || opt.left[0].Digest != df198Sum(amd.manifest) {
		t.Fatalf("one platform: %s %+v left %+v", digest, e, opt.left)
	}
	if !bytes.Equal(read(one, df198Sum(ix)), ix) || !bytes.Equal(read(one, df198Sum(arm.layers[0])), arm.layers[0]) || !bytes.Equal(read(one, df198Sum(armSig)), armSig) {
		t.Fatal("one platform: the blobs")
	}
	if _, err := os.Stat(filepath.Join(one, "blobs/sha256", strings.TrimPrefix(df198Sum(amd.layers[0]), "sha256:"))); err == nil {
		t.Fatal("the other platform's layer is there")
	}
	if _, err := r.c.pullLayout(t.Context(), "app", "v1", t.TempDir(), &ociPull{platform: &ociPlatformDesc{OS: "linux", Architecture: "s390x"}}); !errors.Is(err, errOCIUnknown) {
		t.Fatalf("no such platform: %v", err)
	}

	// All, with referrers: the entries are as oras writes them, and a second registry gives back the same layout.
	all := t.TempDir()
	opt = ociPull{referrers: true}
	_, err = r.c.pullLayout(t.Context(), "app", "v1", all, &opt)
	mustOK(t, err)
	var got []string
	for _, e := range entries(all) {
		got = append(got, e.Digest+" "+e.ArtifactType)
	}
	want := []string{df198Sum(ix) + " ", df198Sum(sig) + " application/vnd.example.sig", df198Sum(armSig) + " application/vnd.example.sig", df198Sum(ofSig) + " application/vnd.example.sig"}
	if slices.Sort(got[1:]); !slices.Equal(got[:1], want[:1]) || len(got) != 4 || !slices.Contains(got, want[1]) || !slices.Contains(got, want[2]) || !slices.Contains(got, want[3]) {
		t.Fatalf("entries: %v", got)
	}
	if e := entries(all); e[1].Annotations["org.example.note"] != "i" && e[2].Annotations["org.example.note"] != "i" && e[3].Annotations["org.example.note"] != "i" {
		t.Fatalf("the referrer's annotations: %+v", e)
	}
	r2 := df198New(t, func(c *ociConfig) { c.Settle = true })
	out, err := r2.c.pushLayout(t.Context(), all, "copy", "")
	mustOK(t, err)
	if len(out) != 4 {
		t.Fatalf("pushed %v", out)
	}
	back := t.TempDir()
	o2 := ociPull{referrers: true}
	_, err = r2.c.pullLayout(t.Context(), "copy", "v1", back, &o2)
	mustOK(t, err)
	if a, b := must(os.ReadFile(filepath.Join(all, "index.json"))), must(os.ReadFile(filepath.Join(back, "index.json"))); !bytes.Equal(a, b) {
		t.Fatalf("index.json:\n%s\n%s", a, b)
	}
	for _, b := range [][]byte{ix, sig, armSig, ofSig, amd.manifest, arm.manifest, amd.config, amd.layers[0], arm.layers[0]} {
		if !bytes.Equal(read(back, df198Sum(b)), b) {
			t.Fatal("a blob differs after the round trip")
		}
	}
	// A layout with only a referrer of what the repository has: it joins its subject.
	late := t.TempDir()
	mustOK(t, os.MkdirAll(filepath.Join(late, "blobs/sha256"), 0o755))
	note := df220Artifact(t, r, "scratch", amd.manifest, "application/vnd.example.note", []byte("a note"), "")
	for _, b := range [][]byte{note, []byte("{}"), []byte("a note")} {
		mustOK(t, os.WriteFile(filepath.Join(late, "blobs/sha256", strings.TrimPrefix(df198Sum(b), "sha256:")), b, 0o644))
	}
	lix := ociIndex{Entries: []ociDesc{{MediaType: ociImageType, Digest: df198Sum(note), Size: int64(len(note)), Annotations: map[string]string{ociRefName: "unrelated"}},
		{MediaType: ociImageType, Digest: df198Sum(note), Size: int64(len(note))}}}
	lix.Entries = lix.Entries[1:]
	mustOK(t, os.WriteFile(filepath.Join(late, "index.json"), lix.encode(), 0o644))
	if _, err := r2.c.pushLayout(t.Context(), late, "copy", ""); err == nil {
		t.Fatal("a layout of no tagged image")
	}
	lix.Entries = append(lix.Entries, ociDesc{MediaType: ociImageType, Digest: df198Sum(amd.manifest), Size: int64(len(amd.manifest)), Annotations: map[string]string{ociRefName: "amd"}})
	for _, b := range [][]byte{amd.manifest, amd.config, amd.layers[0]} {
		mustOK(t, os.WriteFile(filepath.Join(late, "blobs/sha256", strings.TrimPrefix(df198Sum(b), "sha256:")), b, 0o644))
	}
	mustOK(t, os.WriteFile(filepath.Join(late, "index.json"), lix.encode(), 0o644))
	out, err = r2.c.pushLayout(t.Context(), late, "copy", "")
	mustOK(t, err)
	if !slices.Equal(out, []string{"copy:amd@" + df198Sum(amd.manifest), "copy@" + df198Sum(note)}) {
		t.Fatalf("%v", out)
	}
	if got, _ := df220Referrers(t, r2, "copy", amd.manifest, ""); len(got) != 1 || got[0].ArtifactType != "application/vnd.example.note" {
		t.Fatalf("%+v", got)
	}
	var lines bytes.Buffer
	r.c.pull = ociPull{}
	mustOK(t, r.c.command(t.Context(), "graph", []string{"app:v1"}, 0, &lines))
	var nodes []ociGraphNode
	for _, l := range strings.Split(strings.TrimSpace(lines.String()), "\n") {
		var n ociGraphNode
		mustOK(t, json.Unmarshal([]byte(l), &n))
		nodes = append(nodes, n)
	}
	roles := map[string]int{}
	for _, n := range nodes {
		roles[n.Role]++
		if n.Role == "layer" && n.Held != "blob+recipe" && n.Held != "recipe" && n.Held != "blob" {
			t.Fatalf("held: %+v", n)
		}
	}
	if roles["index"] != 1 || roles["manifest"] != 2 || roles["referrer manifest"] != 3 || roles["layer"] != 5 || nodes[1].Platform != "linux/amd64" {
		t.Fatalf("graph: %v\n%s", roles, lines.String())
	}
}

// TestDF220Kept: a superseded layer is rebuilt once for repeated pulls, resumed ranges and clients at the same time; a kept blob
// that was damaged is found out and rebuilt; verify rebuilds whatever is kept; a host without a cache keeps nothing.
func TestDF220Kept(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(53, 60)
	one, two := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files)), df198Make(t, df198Tar(t, time.Unix(2, 0), names[1:], files))
	r.push("app", "v1", one)
	r.settle()
	r.push("app", "v2", two)
	r.settle()
	z := one.layers[0]
	path := "/v2/app/blobs/" + df198Sum(z)
	if r.has(ociBlobDir, z) {
		t.Fatal("not superseded")
	}
	rebuilt := func() int64 { return r.c.stats.Rebuilt }
	_, got := r.want(200, "GET", path, nil)
	if !bytes.Equal(got, z) || rebuilt() != 1 {
		t.Fatalf("first: %d", rebuilt())
	}
	for _, rng := range [][2]int{{0, len(z)}, {len(z) / 3, len(z)}, {7, 1000}, {len(z) - 1, len(z)}} {
		st := 206
		kv := []string{"Range", fmt.Sprintf("bytes=%d-%d", rng[0], rng[1]-1)}
		if rng[0] == 0 && rng[1] == len(z) {
			st, kv = 200, nil
		}
		if _, got := r.want(st, "GET", path, nil, kv...); !bytes.Equal(got, z[rng[0]:rng[1]]) {
			t.Fatalf("range %v", rng)
		}
	}
	if rebuilt() != 1 || r.c.stats.KeptBytes == 0 {
		t.Fatalf("rebuilt %d times, %d bytes from what was kept", rebuilt(), r.c.stats.KeptBytes)
	}
	// Damage, and a host that starts again: the file is proven before it is read.
	kept := r.c.keptPath(sha256.Sum256(z))
	b := must(os.ReadFile(kept))
	b[len(b)/2] ^= 1
	mustOK(t, os.WriteFile(kept, b, 0o644))
	r.open()
	if _, got := r.want(206, "GET", path, nil, "Range", "bytes=10-99"); !bytes.Equal(got, z[10:100]) || r.c.stats.Rebuilt != 1 {
		t.Fatalf("a damaged kept blob: rebuilt %d", r.c.stats.Rebuilt)
	}
	// Clients at the same time, on a host that has nothing yet: one rebuild.
	r.cfg.Dir = t.TempDir()
	r.open()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, _, got := r.do("GET", path, nil); !bytes.Equal(got, z) {
				t.Error("a pull at the same time")
			}
		})
	}
	wg.Wait()
	if r.c.stats.Rebuilt != 1 {
		t.Fatalf("four clients, %d rebuilds", r.c.stats.Rebuilt)
	}
	res, err := r.c.verify(t.Context(), 0)
	mustOK(t, err)
	if res.Rebuilt != 2 || r.c.stats.Rebuilt != 3 || len(res.Bad) > 0 { // both layers, the kept one too
		t.Fatalf("verify rebuilds what was kept: %+v, %d", res, r.c.stats.Rebuilt)
	}
	// Without a cache nothing is kept, as before.
	r.cfg.CacheBytes, r.cfg.Dir = 0, t.TempDir()
	r.open()
	for range 2 {
		r.want(200, "GET", path, nil)
	}
	if r.c.stats.Rebuilt != 2 {
		t.Fatalf("without a cache: %d", r.c.stats.Rebuilt)
	}
	// Removed from the registry: what this host kept is not served.
	r.cfg.CacheBytes, r.cfg.Dir = 64<<20, t.TempDir()
	r.open()
	r.want(200, "GET", path, nil)
	r.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	r.want(404, "GET", path, nil)
}

// FuzzDF220Doc: manifests and indexes with subjects and artifact types; what is taken is taken again from its own bytes alike.
func FuzzDF220Doc(f *testing.F) {
	f.Add([]byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","artifactType":"application/vnd.example+json","config":{"mediaType":"application/vnd.oci.empty.v1+json","digest":"sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a","size":2},"layers":[],"subject":{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a","size":2},"annotations":{"a":"b"}}`), "")
	f.Add([]byte(`{"schemaVersion":2,"manifests":[],"subject":{"digest":"sha256:x","size":1}}`), ociIndexType)
	f.Add([]byte(`{"schemaVersion":2,"artifactType":"x","manifests":[]}`), "")
	f.Fuzz(func(t *testing.T, body []byte, mt string) {
		d, err := parseOCIDoc(body, mt)
		if err != nil {
			return
		}
		if d.Subject != nil {
			if _, ok := parseOCIDigest(d.Subject.Digest); !ok {
				t.Fatal("a subject that is no digest")
			}
		}
		if d.ArtifactType != "" && !ociMediaTypeRE.MatchString(d.ArtifactType) {
			t.Fatal("an artifact type that is no media type")
		}
		again, err := parseOCIDoc(body, d.mediaType)
		if err != nil || again.mediaType != d.mediaType || (again.Subject == nil) != (d.Subject == nil) {
			t.Fatalf("again: %v", err)
		}
		x := d.referrer(df198Sum(body))
		if x.Size != int64(len(body)) || x.MediaType != d.mediaType {
			t.Fatal("the referrer's descriptor")
		}
	})
}
