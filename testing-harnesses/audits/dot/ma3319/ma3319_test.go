package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
 "maps"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMA3319SignedClassificationCompatibility(t *testing.T) {
	defer ma3319Projection.Store(false)
	src, authOnly, dest := df99Chains(t, 12)
    // The destination factory iterates authOnly to import real closure bases.
    // Plain additions belong to the complete source expectation, not that map.
    want:=maps.Clone(authOnly)
	seed := make([]byte, 2<<20)
	rng := rand.New(rand.NewPCG(55, 299))
	for i := range seed {
		seed[i] = byte(rng.Uint64())
	}
	for i := range 8 {
		k := fmt.Sprintf("cur/plain%02d", i)
		b := bytes.Clone(seed)
		b[len(b)-1] = byte(i)
		src.put(k, b)
		want[k] = b
	}
	var stock syncStats

	for arm := range 4 {
		ma3319Projection.Store(arm != 0)
		d := dest(true)
		creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
		source := NewServer(src.s, creds, defaultRegion)
		var fullN, fullBytes, projectedN, classBytes, echoFallback atomic.Int64
		var pendingEcho atomic.Bool
		local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != nativeBatchDescribe && r.URL.Path != zeros3SyncInfoPath {
				source.ServeHTTP(w, r)
				return
			}
			rec := httptest.NewRecorder()
			source.ServeHTTP(rec, r)
			reply := rec.Body.Bytes()
			if r.URL.Path == zeros3SyncInfoPath && arm == 2 {
				reply = bytes.Replace(reply, []byte("\"native_authority_classification\""), []byte("\"previous_peer_field\""), 1)
			}
			if r.URL.Path == nativeBatchDescribe {
				if bytes.Contains(reply, []byte("\"projection\":\"authority-v1\"")) {
					projectedN.Add(1)
					classBytes.Add(int64(len(reply)))
					if arm == 3 {
						pendingEcho.Store(true)
						// Simulate an upgrade boundary with a missing echo.
						reply = bytes.Replace(reply, []byte("\"projection\":\"authority-v1\""), []byte("\"old_field\":\"authority-v1\""), 1)
					}
				} else {
					fullN.Add(1)
					fullBytes.Add(int64(len(reply)))
					if pendingEcho.Swap(false) {
						echoFallback.Add(1)
					}
				}
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(rec.Code)
			w.Write(reply)
		}))
		remote := httptest.NewServer(NewServer(d.s, creds, defaultRegion))
		versions := map[string]int{}
		for k := range want {
			versions[k] = df88Versions(d.s, k)
		}
		from := syncClientConfig{Endpoint: local.URL, Bucket: "b", Creds: creds, Region: defaultRegion}
		to := syncClientConfig{Endpoint: remote.URL, Bucket: "b", Creds: creds, Region: defaultRegion}
		res, e := replicateNamespace(namespaceReplicateConfig{Source: from, SourcePrefix: "cur", Dest: to, DestPrefix: "cur", PreferAuthority: true, NativeBatch: true})
		local.Close()
		remote.Close()
		mustOK(t, e)
		if !res.OK() || res.Replicated != len(want) {
			t.Fatal("replication outcomes", arm, res)
		}
		if arm == 0 {
			stock = res.Stats

		} else if res.Stats != stock {
			t.Fatal("classification changed transfer accounting", arm, stock, res.Stats)
		}
		for k, b := range want {
			_, got, e := d.s.GetObject("b", k)
			mustOK(t, e)
			if !bytes.Equal(got, b) || df88Versions(d.s, k) != versions[k]+1 {
				t.Fatal("changed publication", arm, k)
			}
		}
		gotN := projectedN.Load()
		if arm == 0 || arm == 2 {
			if gotN != 0 {
				t.Fatal("old peer saw an unsupported projection", arm, gotN)
			}
		} else if gotN == 0 {
			t.Fatal("expected a signed projected response", arm)
		}
		if arm == 3 && echoFallback.Load() == 0 {
			t.Fatal("missing echo did not fall back", fullN.Load())
		}
		t.Logf("MA3319 exact arm=%d objects=%d full=%d full_bytes=%d projected=%d projected_bytes=%d observed_fallback=%d", arm, len(want), fullN.Load(), fullBytes.Load(), gotN, classBytes.Load(), echoFallback.Load())
		mustOK(t, d.s.Close())
	}
}
func TestMA3319ClassEchoValidation(t *testing.T) {
	req := []nativeBatchObject{{Bucket: "b", Key: "k"}}
	for _, x := range []struct {
		marker    string
		key       string
		authority any
		ok        bool
	}{
		{"authority-v1", "k", true, true}, {"authority-v1", "k", false, true},
		{"", "k", true, false}, {"other", "k", false, false}, {"authority-v1", "other", true, false}, {"authority-v1", "k", nil, false},
	} {
		j, e := json.Marshal(map[string]any{"projection": x.marker, "bucket": "b", "key": x.key, "protocol": zeros3SyncProtocolVersion, "cdc": zeros3SyncCDCFormat, "hash": zeros3SyncHashAlgorithm, "authoritative": x.authority})
		mustOK(t, e)
		bits, ok := ma3319ReadClass([]nativeBatchItem{{Status: http.StatusOK, Body: j}}, req)
		if ok != x.ok || ok && bits[0] != x.authority {
			t.Fatal("echo verdict changed", x, ok)
		}
	}
	t.Log("MA3319 exact echo/name/missing-bit verdicts")
}
