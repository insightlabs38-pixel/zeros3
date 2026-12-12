//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA2322WholeAdmissionBoundary(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "")
	originalCache, originalDisk, originalSmall, originalNative := chunkCacheDefaultBytes, remoteDiskCacheBytes, smallObjectSegments, nativeColdRecords
	defer func() {
		chunkCacheDefaultBytes, remoteDiskCacheBytes, smallObjectSegments, nativeColdRecords = originalCache, originalDisk, originalSmall, originalNative
		ma2318Enabled.Store(false)
	}()
	chunkCacheDefaultBytes, remoteDiskCacheBytes, smallObjectSegments, nativeColdRecords = 2<<20, 0, false, true
	creds := Credentials{AccessKeyID: "MA2322SYNTHETICLOOPBACK", SecretAccessKey: "MA2322SyntheticLoopbackCredentialTestOnly"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	type fixture struct {
		key  string
		data []byte
		sum  [32]byte
	}
	for _, source := range []string{"nginx-1.28.3.tar.gz", "zstd-1.5.7.tar.gz"} {
		t.Run(source, func(t *testing.T) {
			af, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), source))
			mustOK(t, e)
			gz, e := gzip.NewReader(af)
			mustOK(t, e)
			raw, e := io.ReadAll(gz)
			mustOK(t, e)
			mustOK(t, gz.Close())
			mustOK(t, af.Close())
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			// The publication pipeline needs enough bodies to form a sealable pack.
			// These fixed source slices are not part of the measured key sets.
			for i := range 32 {
				a := i * (len(raw) - (260 << 10)) / 31
				_, e := s.PutObject("b", fmt.Sprintf("ballast-%02d", i), raw[a:a+(260<<10)], "application/octet-stream", nil)
				mustOK(t, e)
			}
			groups := make(map[int][]fixture)
			for _, kib := range []int{109, 116, 123} {
				var seen uint32
				n := kib << 10
				for offset := 0; offset+n <= len(raw) && len(groups[kib]) < 4; offset += 12793 {
					data := raw[offset : offset+n]
					if cut, _, _ := cdcCut(data, 0, 0); cut != 0 && cut != len(data) {
						continue
					}
					sum := sha256.Sum256(data)
					bit := uint32(1) << (sum[0] & (chunkCacheShards - 1))
					if seen&bit != 0 {
						continue
					}
					seen |= bit
					k := fmt.Sprintf("len%d-%d", kib, len(groups[kib]))
					_, e := s.PutObject("b", k, data, "application/octet-stream", nil)
					mustOK(t, e)
					groups[kib] = append(groups[kib], fixture{k, data, sum})
				}
				if len(groups[kib]) != 4 {
					t.Fatal("insufficient whole fixtures", kib, len(groups[kib]))
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			res, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Tier: "cold"})
			mustOK(t, e)
			if res.PacksRewritten == 0 {
				t.Fatal("no cold pack rewritten")
			}
			r := newDF22Remote(t)
			off := df23Offload(t, dir, r, "")
			// Reads are intentionally allowed to resolve locally: a store with
			// offloaded cold ballast still carves capacity from its hot/local
			// content. We require a real remote installation, not that every
			// fixture digest resolve through an offloaded pack.
			if !off.hasRemoteBodies() {
				t.Fatal("no real offloaded ballast")
			}
			mustOK(t, off.Close())
			for rep := range 3 {
				for arm := range 5 {
					mode := (rep*2 + arm) % 5
					reserve := []int64{0, 256 << 10, 0, 128 << 10, 64 << 10}[mode]
					ma2318Enabled.Store(reserve > 0)
					ma2321Reservation.Store(reserve)
					for _, kib := range []int{109, 116, 123} {
						if v, ok := remoteStores.LoadAndDelete(filepath.Clean(dir)); ok {
							v.(*remoteStore).http.CloseIdleConnections()
						}
						serving, e := OpenStore(dir)
						mustOK(t, e)
						ts := httptest.NewServer(NewServer(serving, creds, "us-east-1"))
						rs, e := remoteStoreFor(dir)
						mustOK(t, e)
						for wave := range 10 {
							before := rs.snapshot()
							st := time.Now()
							c0 := df72CPU()
							for _, v := range groups[kib] {
								req := mustSignedRequest(t, signer, http.MethodGet, ts.URL+"/b/"+v.key, nil)
								resp, e := ts.Client().Do(req)
								mustOK(t, e)
								data, e := io.ReadAll(resp.Body)
								mustOK(t, e)
								mustOK(t, resp.Body.Close())
								if resp.StatusCode != http.StatusOK || !bytes.Equal(data, v.data) {
									t.Fatal("whole-read mismatch", v.key, resp.StatusCode)
								}
							}
							cpu, wall := df72CPU()-c0, time.Since(st)
							limit := time.Now().Add(time.Second)
							for rs.ahead.Load() > 0 && time.Now().Before(limit) {
								time.Sleep(time.Millisecond)
							}
							if rs.ahead.Load() != 0 {
								t.Fatal("remote prefetch did not settle")
							}
							marked := 0
							for _, v := range groups[kib] {
								sh := serving.ccache.shard(&v.sum)
								sh.mu.RLock()
								e := sh.m[v.sum]
								sh.mu.RUnlock()
								if e != nil {
									marked++
								}
							}
							stats, remote := serving.ccache.stats(), remoteStatsDelta(rs.snapshot(), before)
							t.Logf("MA2322 row source=%s rep=%d mode=%d reserve=%d kib=%d wave=%d cached=%d admits=%d hits=%d gets=%d bytes=%d cpu=%d wall=%d", source, rep, mode, reserve, kib, wave, marked, stats.Admits, stats.Hits, remote.Gets, remote.GetBytes, cpu, wall)
							if wave >= 2 {
								want := 0
								if int64(kib<<10)+128 <= serving.ccache.budget/chunkCacheShards {
									want = 4
								}
								if marked != want {
									t.Fatalf("whole chunk admission: got %d want %d for %d KiB, reserve %d", marked, want, kib, reserve)
								}
							}
						}
						ts.Close()
						mustOK(t, serving.Close())
					}
				}
			}
		})
	}
}
