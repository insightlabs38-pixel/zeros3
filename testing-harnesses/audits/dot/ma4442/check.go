package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

type replay4442 struct {
	SourceBlob string
	Objects    []struct{ ID, Size int }
	Reads      []struct{ ID, MS, Lo, Hi int }
}

func ok4442(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4442TraceGeometryNative(t *testing.T) {
	var tz replay4442
	raw, e := os.ReadFile("../intervals.json")
	ok4442(t, e)
	ok4442(t, json.Unmarshal(raw, &tz))
	if tz.SourceBlob != "1373fcc082d1ad3e9841d0bb90496868afe7d214" || len(tz.Objects) != 2 || len(tz.Reads) != 27 {
		t.Fatal("wrong signed trace subset")
	}
	db, ahead, cache, adaptive := remoteDiskCacheBytes, remoteAheadBytes, remoteCacheBytes, remoteAdaptive
	defer func() {
		remoteDiskCacheBytes, remoteAheadBytes, remoteCacheBytes, remoteAdaptive = db, ahead, cache, adaptive
	}()
	remoteDiskCacheBytes = 0
	remoteAdaptive = false
	creds := Credentials{AccessKeyID: "MA4442", SecretAccessKey: "local-signed-only"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	dst, e := OpenStore(t.TempDir())
	ok4442(t, e)
	defer dst.Close()
	ok4442(t, dst.CreateBucket("remote"))
	remote := httptest.NewServer(NewServer(dst, creds, "us-east-1"))
	defer remote.Close()
	dir := t.TempDir()
	var src *Store
	var source *httptest.Server
	var cfg syncClientConfig
	open := func() {
		src, e = OpenStore(dir)
		ok4442(t, e)
		source = httptest.NewServer(NewServer(src, creds, "us-east-1"))
		cfg = syncClientConfig{Endpoint: source.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: source.Client()}
	}
	finish := func() { source.Close(); ok4442(t, src.Close()); closeRemoteStore(dir) }
	open()
	defer func() { source.Close(); src.Close(); closeRemoteStore(dir) }()
	ok4442(t, src.CreateBucket("b"))
	payload := map[int][]byte{}
	for _, o := range tz.Objects {
		b := make([]byte, o.Size)
		R := rand.New(rand.NewPCG(4442, uint64(o.ID+1)))
		for i := 0; i+8 <= len(b); i += 8 {
			bits := R.Uint64()
			for j := range 8 {
				b[i+j] = byte(bits >> uint(8*j))
			}
		}
		r, body, e := cfg.signAndDo(t.Context(), http.MethodPut, fmt.Sprintf("/b/object-%d", o.ID), b, nil)
		ok4442(t, e)
		if r.StatusCode != 200 {
			t.Fatal("PUT", r.StatusCode, string(body))
		}
		src.sealSegments()
		payload[o.ID] = b
	}
	finish()
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok4442(t, e)
	ok4442(t, RemoteInit(dir, remoteConfig{Endpoint: remote.URL, Bucket: "remote", Prefix: "ma4442", Region: "us-east-1"}))
	open()
	o := DefaultRemoteOffloadOptions()
	o.Apply = true
	rep, e := src.remoteOffload(o)
	ok4442(t, e)
	if rep.Packs == 0 || rep.VerifyBytes != rep.ObjectBytes {
		t.Fatalf("fixture not genuinely remote: %+v", rep)
	}
	t.Logf("MA4442 verified actual remote offload packs=%d bytes=%d", rep.Packs, rep.ObjectBytes)
	// Reuse the same verified physical geometry. Fixed read-ahead and the
	// loopback endpoint isolate source-byte/request counts, not latency.
	finish()
	for round := range 2 {
		for j := range 2 {
			arm := (round + j) % 2
			remoteCacheBytes = 16 << 20
			remoteAheadBytes = 0
			if arm == 1 {
				remoteAheadBytes = 4 << 20
			}
			open()
			cl, e := remoteStoreFor(dir)
			ok4442(t, e)
			var logical int64
			last := -1
			for i, x := range tz.Reads {
				p := payload[x.ID]
				if x.MS < last || x.Lo < 0 || x.Lo > x.Hi || x.Hi >= len(p) {
					t.Fatal("bad read shape", i, x)
				}
				last = x.MS
				logical += int64(x.Hi - x.Lo + 1)
				var h map[string]string
				code := 200
				if x.Lo != 0 || x.Hi != len(p)-1 {
					h = map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", x.Lo, x.Hi)}
					code = 206
				}
				resp, body, e := cfg.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/b/object-%d", x.ID), nil, h)
				ok4442(t, e)
				if resp.StatusCode != code || !bytes.Equal(body, p[x.Lo:x.Hi+1]) {
					t.Fatal("signed range bytes changed", i, resp.StatusCode, len(body))
				}
			}
			finish()
			x := cl.snapshot()
			if x.Gets == 0 || x.GetBytes == 0 || x.Failures != 0 {
				t.Fatalf("did not hit genuine remote cleanly: %+v", x)
			}
			t.Logf("MA4442 round=%d arm=%d logical=%d remote_bytes=%d gets=%d pref_pages=%d hits=%d", round, arm, logical, x.GetBytes, x.Gets, x.PrefetchPages, x.PageHits)
		}
	}
}
