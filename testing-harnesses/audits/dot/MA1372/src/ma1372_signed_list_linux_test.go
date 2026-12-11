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

func TestMA1372ParallelShortRaw(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, lane := range []struct {
		name     string
		size     int
		metadata bool
	}{
		{"tiny", 1024, false}, {"4k", 4096, false}, {"rich-metadata", 1024, true},
	} {
		t.Run(lane.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 1200 {
				k := fmt.Sprintf("folder/k-%06d", i)
				var fields map[string]string
				if lane.metadata {
					fields = map[string]string{"note": string(bytes.Repeat([]byte("meta "), 120))}
				}
				_, e := s.PutObject("b", k, df72Text(i+500, lane.size), "text/plain", fields)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			creds := Credentials{AccessKeyID: "AKIAMA1372LOCAL001", SecretAccessKey: "MA1372LocalFixtureOnlyNeverReal0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			defer ma1372KeepShortRaw.Store(false)
			var stores [2]*Store
			var servers [2]*httptest.Server
			for mode := range stores {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				ma1372KeepShortRaw.Store(mode == 1)
				r, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
				mustOK(t, e)
				if r.PacksWritten == 0 {
					t.Fatal("no genuine offline repack")
				}
				store, e := OpenStore(dir)
				mustOK(t, e)
				defer store.Close()
				stores[mode] = store
				v, e := store.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("fixture deep verify")
				}
				var raw int
				var pbytes int64
				for _, p := range store.packSnap().packs {
					pbytes += p.size
				}
				for i := range 1200 {
					key := fmt.Sprintf("folder/k-%06d", i)
					obj, e := store.lookupObject("b", key)
					mustOK(t, e)
					loc, ok := store.packLookup(obj.manifestSHA256)
					if !ok {
						t.Fatal("missing packed manifest")
					}
					if loc.codec == packCodecRaw {
						raw++
					}
				}
				if mode == 1 && !lane.metadata && raw != 1200 {
					t.Fatal("did not hold short manifests raw", raw)
				}
				srv := httptest.NewServer(NewServer(store, creds, "us-east-1"))
				defer srv.Close()
				servers[mode] = srv
				t.Logf("MA1372-store lane=%s mode=%d packs_written=%d pack_bytes=%d raw_manifests=%d", lane.name, mode, r.PacksWritten, pbytes, raw)
			}
			var want []byte
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					s := stores[mode]
					srv := servers[mode]
					s.purgeReadCaches()
					s.fds.purge()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					resp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
					got, e := io.ReadAll(resp.Body)
					mustOK(t, e)
					mustOK(t, resp.Body.Close())
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if resp.StatusCode != http.StatusOK {
						t.Fatal("signed status", resp.StatusCode)
					}
					if mode == 0 && pair == 0 {
						want = got
					}
					if !bytes.Equal(got, want) {
						t.Fatal("LIST XML mismatch")
					}
					t.Logf("MA1372-read lane=%s mode=%d pair=%d wall=%d alloc=%d", lane.name, mode, pair, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
