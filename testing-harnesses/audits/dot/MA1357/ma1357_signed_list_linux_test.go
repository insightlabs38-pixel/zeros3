package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA1357SignedAdaptiveList(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name         string
		low, scatter bool
	}{
		{"default-scatter", false, true}, {"limited-scatter", true, true}, {"limited-clustered", true, false},
	} {
		t.Run(lane.name, func(t *testing.T) {
			if lane.low {
				t.Setenv("ZEROS3_PACK_FDS", "16")
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			const groups, per = 40, 30
			for g := range groups {
				for i := range per {
					index := g*per + i
					if lane.scatter {
						index = i*groups + g
					}
					key := fmt.Sprintf("folder/item-%06d", index)
					_, e := s.PutObject("b", key, b4Body(index, 1024), "text/plain", nil)
					mustOK(t, e)
				}
				s.sealSegments()
			}
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			creds := Credentials{AccessKeyID: "AKIAMA1357LOCAL001", SecretAccessKey: "MA1357FixtureOnlyNotARealCredential0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			defer ma1357Enabled.Store(false)
			cli := server.Client()
			var want []byte
			for pair := range 6 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					ma1357Enabled.Store(mode == 1)
					s.purgeReadCaches()
					s.fds.purge()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					opens := s.fds.opens.Load()
					start := time.Now()
					resp := doSignedRequest(t, cli, server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
					got, e := io.ReadAll(resp.Body)
					mustOK(t, e)
					mustOK(t, resp.Body.Close())
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if resp.StatusCode != http.StatusOK || !bytes.Contains(got, []byte("<KeyCount>1000</KeyCount>")) {
						t.Fatal("expected signed full LIST page", resp.StatusCode)
					}
					if pair == 0 && mode == 0 {
						want = got
					}
					if !bytes.Equal(got, want) {
						t.Fatal("signed LIST XML changed")
					}
					t.Logf("MA1357 lane=%s pair=%d mode=%d opens=%d wall=%d alloc=%d xml=%d", lane.name, pair, mode, s.fds.opens.Load()-opens, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, len(got))
				}
			}
		})
	}
}
