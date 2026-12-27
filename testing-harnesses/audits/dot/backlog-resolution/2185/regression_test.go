package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"testing"
)

func actionField2185(num int, b []byte) []byte {
	out := binary.AppendUvarint(nil, uint64(num<<3|2))
	return append(binary.AppendUvarint(out, uint64(len(b))), b...)
}
func actionVarint2185(num int, v uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(num<<3)), v)
}
func actionResult2185(name string, body []byte) []byte {
	sum := sha256.Sum256(body)
	d := append(actionField2185(1, []byte(hex.EncodeToString(sum[:]))), actionVarint2185(2, uint64(len(body)))...)
	return actionField2185(2, append(actionField2185(1, []byte(name)), actionField2185(2, d)...))
}
func TestBacklogActualActionLease2185(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2185", SecretAccessKey: "OwnedActionRootLease"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	tree, e := s.FileTreeCreate()
	must(e)
	f, e := newActFront(ctx, actionsConfig{Peer: peer, Tree: tree.Tree, Dir: t.TempDir(), CacheBytes: 16 << 20, MaxBlob: 16 << 20, Log: io.Discard})
	must(e)
	front := httptest.NewServer(f)
	body, e := os.ReadFile("/tmp/zs-resume/studies/2117/actual.h5")
	must(e)
	sum := sha256.Sum256(body)
	key := sha256.Sum256([]byte("actual action lease reference"))
	result := actionResult2185("actual.h5", body)
	do := func(method, p string, b []byte) (int, []byte) {
		r, e := http.NewRequest(method, front.URL+p, bytes.NewReader(b))
		must(e)
		v, e := front.Client().Do(r)
		must(e)
		defer v.Body.Close()
		out, e := io.ReadAll(v.Body)
		must(e)
		return v.StatusCode, out
	}
	if code, b := do(http.MethodPut, "/cas/"+hex.EncodeToString(sum[:]), body); code != 200 {
		t.Fatal(code, string(b))
	}
	if code, b := do(http.MethodPut, "/ac/"+hex.EncodeToString(key[:]), result); code != 200 {
		t.Fatal(code, string(b))
	}
	front.Close()
	f.close()
	token := newUUIDv7()
	request := func(gen uint64, hold bool) (*actSet, error) {
		q := url.Values{"tree": {tree.Tree}, "action": {hex.EncodeToString(key[:])}}
		if gen != 0 {
			q.Set("generation", fmtUint2185(gen))
		}
		if hold {
			q.Set("hold", token)
		}
		r, b, e := peer.signAndDo(ctx, http.MethodGet, zeros3ActionsPath+"?"+q.Encode(), nil, nil)
		if e != nil {
			return nil, e
		}
		if r.StatusCode != 200 {
			return nil, nativeError(r, b)
		}
		return parseActSet(b)
	}
	held, e := request(0, true)
	must(e)
	if len(held.actions) != 1 || held.actions[0].how != actHit || !bytes.Equal(held.actions[0].result, result) {
		t.Fatal("held result not exact")
	}
	gen := held.blobs.gen
	if gen == 0 {
		t.Fatal("held generation missing")
	}
	trim, e := s.actCommit(tree.Tree, &actSet{}, 0, 1, 0)
	must(e)
	if trim.TrimmedActions < 1 {
		t.Fatal("actual trim did not remove action", trim)
	}
	latest, e := request(0, false)
	must(e)
	if latest.actions[0].how == actHit {
		t.Fatal("latest still offers trimmed result")
	}
	dropped, e := s.FileTreeRetain(tree.Tree, 1)
	t.Logf("actual retention while held dropped=%d error=%v", dropped, e)
	// The pinned generation must remain readable even after the latest head changes.
	old, e := request(gen, true)
	must(e)
	if old.actions[0].how != actHit || !bytes.Equal(old.actions[0].result, result) {
		t.Fatal("held historical result changed")
	}
	// Fresh native client, no prior cache or staged file. Fetch the actual closure via its held generation.
	c, e := newOCIClient(ociConfig{Peer: peer, Tree: tree.Tree, Dir: t.TempDir(), CacheBytes: 1 << 20, Log: io.Discard})
	must(e)
	if len(old.blobs.files) != 1 {
		t.Fatal(old.blobs.files)
	}
	b := &old.blobs.files[0]
	var got bytes.Buffer
	must(c.stream(ctx, b, 0, b.size, &got))
	if !bytes.Equal(got.Bytes(), body) {
		t.Fatal("held body differs")
	}
	s.rootHolds.release(token, nil)
	dropped, e = s.FileTreeRetain(tree.Tree, 1)
	must(e)
	gens, e := s.FileTreeGenerations(tree.Tree)
	must(e)
	if slices.Contains(gens, gen) {
		t.Fatal("released generation retained", gens)
	}
	if _, e := request(gen, false); e == nil {
		t.Fatal("released old result still addressable")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual held action generation=%d result and closure=%d bytes, latest trimmed, post-release retention dropped=%d, exact old client read", gen, len(body), dropped)
}
func fmtUint2185(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
