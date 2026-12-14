package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA2944AuthorityReachability(t *testing.T) {
	t.Cleanup(func() { ma2939Mode.Store(0); ma2944Summary.Store(false) })
	root, err := os.MkdirTemp(filepath.Join("..", "tmp"), "auth-summary-ext4.")
	mustOK(t, err)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 || !agWanted {
		t.Fatal("run on ext4 with native groups")
	}
	const n = 8192
	key := func(i int) string { return fmt.Sprintf("o/%07d", i) }
	body := func(i int) []byte { return genRandomBytes(int64(2944000+i), 1024) }
	signed := 0
	for _, lane := range []string{"dense", "mixed", "lean"} {
		func() {
			dir := filepath.Join(root, lane)
			defer os.RemoveAll(dir)
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("audit"))
			var wantLive, wantOrphans []string
			gone := make([]bool, n)
			for i := range n {
				b := body(i)
				_, e := s.PutObject("audit", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				has := lane == "dense" || lane == "mixed" && i%4 != 3 || lane == "lean" && i%173 == 0
				if has {
					cur, _, e := s.HeadObject("audit", key(i))
					mustOK(t, e)
					m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
					mustOK(t, e)
					pieces, e := chunkPieces(m)
					mustOK(t, e)
					d := sha256.Sum256(b)
					mustOK(t, s.authPublish(&authRecord{SHA: d, Form: authFormPin, Gen: 1, Size: m.TotalLength, Pieces: pieces}))
					if lane == "mixed" && i%8 == 0 {
						gone[i] = true
						wantOrphans = append(wantOrphans, hex.EncodeToString(d[:]))
					} else {
						wantLive = append(wantLive, hex.EncodeToString(d[:]))
					}
				}
				if i%1024 == 1023 {
					s.sealSegments()
				}
			}
			for i := range gone {
				if gone[i] {
					mustOK(t, s.DeleteObject("audit", key(i)))
				}
			}
			if len(wantOrphans) > 0 {
				z := 0
				prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "audit", KeepLast: &z})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&prune))
			}
			aliases := make([]int, 16)
			for j := range aliases {
				i := j*311 + 5
				for gone[i] {
					i++
				}
				aliases[j] = i
				_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: "audit", SrcKey: key(i), DstBucket: "audit", DstKey: fmt.Sprintf("alias/%03d", j)})
				mustOK(t, e)
			}
			s.sealSegments()
			slices.Sort(wantLive)
			slices.Sort(wantOrphans)
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			tree0 := hashTree(t, filepath.Join(dir, "bodies", "groups"))
			var ref reachabilityResult
			for p := range 7 {
				for seq := range 2 {
					m := (p + seq) % 2
					ma2939Mode.Store(1)
					ma2944Summary.Store(m == 1)
					s.purgeServingCaches()
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					w, c := time.Now(), df72CPU()
					got, e := s.reachabilityScan(false, nil)
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&after)
					mustOK(t, e)
					if !got.OK() || got.AuthFiles != len(wantLive)+len(wantOrphans) || !slices.Equal(got.AuthLive, wantLive) || !slices.Equal(got.AuthOrphans, wantOrphans) {
						t.Fatalf("native roster differs lane=%s files=%d live=%d/%d orphan=%d/%d issues=%v", lane, got.AuthFiles, len(got.AuthLive), len(wantLive), len(got.AuthOrphans), len(wantOrphans), got.Issues)
					}
					if p == 0 && seq == 0 {
						ref = got
					} else if got.AuthManifests != ref.AuthManifests || got.CurrentRootCount != ref.CurrentRootCount || got.HistoricalRootCount != ref.HistoricalRootCount ||
						!reflect.DeepEqual(ref.ReferencedChunks, got.ReferencedChunks) || !reflect.DeepEqual(ref.ManifestSHA, got.ManifestSHA) ||
						!reflect.DeepEqual(ref.ChunkLength, got.ChunkLength) || !reflect.DeepEqual(ref.Issues, got.Issues) {
						t.Fatal("reachability roots, contents or issues changed", lane, m)
					}
					if p == 0 {
						svr, signer := newTestServerAndSignerFor(t, s)
						for j := range 40 {
							i := (j*911 + 179) % n
							for gone[i] {
								i = (i + 1) % n
							}
							pathKey := key(i)
							if j >= 36 {
								i = aliases[j-36]
								pathKey = fmt.Sprintf("alias/%03d", j-36)
							}
							req, path, q := mustAuthTestRequest("GET", "/audit/"+pathKey, nil)
							req.Header.Set("Range", "bytes=3-514")
							signTestRequest(t, req, signer, path, q, nil, time.Now(), nil)
							dst := httptest.NewRecorder()
							svr.ServeHTTP(dst, req)
							if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), body(i)[3:515]) {
								t.Fatal("changed signed served bytes", lane, m, i, dst.Code)
							}
							signed++
						}
					}
					t.Logf("MA2944 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d files=%d live=%d orphan=%d", lane, p, []string{"stock", "summary"}[m], cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, got.AuthFiles, len(got.AuthLive), len(got.AuthOrphans))
				}
			}
			if tree0 != hashTree(t, filepath.Join(dir, "bodies", "groups")) {
				t.Fatal("scan mutated ext4 group tree", lane)
			}
		}()
	}
	t.Logf("MA2944 complete signed=%d", signed)
}

func TestMA2944Lifecycle(t *testing.T) {
	ma2939Mode.Store(1)
	ma2944Summary.Store(true)
	t.Cleanup(func() { ma2939Mode.Store(0); ma2944Summary.Store(false) })
	t.Run("delta-and-reclaim", TestAuthorityDeltaLifecycleAndReclaim)
	t.Run("graph-equivalence", TestDF82GraphAuthorityMatchesFullScan)
	t.Run("graph-transient", TestDF82GraphTransientRecords)
}
