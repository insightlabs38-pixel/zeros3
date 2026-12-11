package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func TestMA1374CompressedListScratch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, lane := range []struct {
		name     string
		size     int
		metadata int
	}{
		{"tiny", 1024, 0}, {"4k", 4096, 0}, {"rich-metadata", 1024, 600}, {"long-metadata", 1024, 2700}, {"opaque-metadata", 4096, 600},
	} {
		t.Run(lane.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 1200 {
				k := fmt.Sprintf("folder/k-%06d", i)
				var fields map[string]string
				if lane.metadata > 0 {
					fields = map[string]string{"note": string(bytes.Repeat([]byte("meta "), lane.metadata/5))}
					if lane.name == "opaque-metadata" {
						fields["note"] = base64.StdEncoding.EncodeToString(b4Body(i, lane.metadata))
					}
				}
				_, e := s.PutObject("b", k, df72Text(i+500, lane.size), "text/plain", fields)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			creds := Credentials{AccessKeyID: "AKIAMA1374LOCAL001", SecretAccessKey: "MA1374LocalFixtureOnlyNeverReal0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			defer ma1374CompressedScratch.Store(false)
			var firstPacks []string
			var stores [2]*Store
			var servers [2]*httptest.Server
			for mode := range stores {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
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
				var packNames []string
				for _, p := range store.packSnap().packs {
					pbytes += p.size
					packNames = append(packNames, filepath.Base(p.path))
				}
				sort.Strings(packNames)
				if mode == 0 {
					firstPacks = packNames
				} else if !slices.Equal(firstPacks, packNames) {
					t.Fatal("ordinary repack pack names differ", firstPacks, packNames)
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
				ma1374CompressedScratch.Store(mode == 1)
				page, e := store.ListObjectsV2("b", "", "", "", 1000)
				mustOK(t, e)
				useful := store.listManifestScratchUseful(page)
				t.Logf("MA1374-gate lane=%s mode=%d useful=%t", lane.name, mode, useful)
				if lane.name == "rich-metadata" || lane.name == "opaque-metadata" {
					if useful != (mode == 1) {
						t.Fatal("unexpected compressed gate", lane.name, mode, useful)
					}
				}
				if lane.name == "long-metadata" && useful {
					t.Fatal("long metadata must bypass scratch")
				}
				srv := httptest.NewServer(NewServer(store, creds, "us-east-1"))
				defer srv.Close()
				servers[mode] = srv
				t.Logf("MA1374-store lane=%s mode=%d packs_written=%d pack_bytes=%d raw_manifests=%d", lane.name, mode, r.PacksWritten, pbytes, raw)
			}
			var want []byte
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					ma1374CompressedScratch.Store(mode == 1)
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
					t.Logf("MA1374-read lane=%s mode=%d pair=%d wall=%d alloc=%d", lane.name, mode, pair, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
