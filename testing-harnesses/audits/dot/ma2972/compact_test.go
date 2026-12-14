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

func TestMA2972StatsRecordSizes(t *testing.T) {
	root, err := os.MkdirTemp(filepath.Join("..", "tmp"), "auth-stats-ext4.")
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
	for _, lane := range []string{"dense", "mixed", "legacy"} {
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
				has := lane == "dense" || lane == "legacy" && i%3 != 2 || lane == "mixed" && i%4 != 3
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
			grouptree := func() string {
				path := filepath.Join(dir, "bodies", "groups")
				_, err := os.Stat(path)
				if os.IsNotExist(err) {
					return ""
				}
				mustOK(t, err)
				return hashTree(t, path)
			}
			tree0 := grouptree()
			if lane == "legacy" {
				_, e := s.agUngroup()
				mustOK(t, e)
				mustOK(t, s.Close())
				s, e = OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				tree0 = grouptree()
			}
			old, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			if !old.OK() || !slices.Equal(old.AuthLive, wantLive) || !slices.Equal(old.AuthOrphans, wantOrphans) {
				t.Fatalf("fixture roster mismatch %s live %d/%d orphan %d/%d", lane, len(old.AuthLive), len(wantLive), len(old.AuthOrphans), len(wantOrphans))
			}
			var ref StatsResult
			for p := 0; p < 5; p++ {
				for o := 0; o < 5; o++ {
					m := (p + o) % 5
					ma2969SingleLookup.Store(m == 1 || m == 3)
					ma2972Share.Store(m == 2 || m == 3)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					w, c := time.Now(), df72CPU()
					got, e := s.computeStats(statsScope{})
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&after)
					mustOK(t, e)
					if got.Authority == nil || got.Authority.RecordFileBytes <= 0 {
						t.Fatal("no authority storage accounting")
					}
					if p == 0 && o == 0 {
						ref = got
					}
					if !reflect.DeepEqual(ref, got) {
						t.Fatalf("full stats differs %s arm=%d authority %+v vs %+v", lane, m, ref.Authority, got.Authority)
					}
					if p == 0 {
						cfg := statsScope{bucket: "audit", prefix: "alias/"}
						got, e := s.computeStats(cfg)
						mustOK(t, e)
						ma2969SingleLookup.Store(false)
						ma2972Share.Store(false)
						want, e := s.computeStats(cfg)
						mustOK(t, e)
						if !reflect.DeepEqual(got, want) {
							t.Fatal("prefix stats differs", lane, m)
						}
						ma2969SingleLookup.Store(m == 1 || m == 3)
						ma2972Share.Store(m == 2 || m == 3)
						svr, signer := newTestServerAndSignerFor(t, s)
						for j := range 24 {
							i := aliases[j%len(aliases)]
							req, path, q := mustAuthTestRequest("GET", "/audit/"+key(i), nil)
							req.Header.Set("Range", "bytes=3-514")
							signTestRequest(t, req, signer, path, q, nil, time.Now(), nil)
							dst := httptest.NewRecorder()
							svr.ServeHTTP(dst, req)
							if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), body(i)[3:515]) {
								t.Fatal("signed exactness differs", lane, m, i)
							}
							signed++
						}
					}
					t.Logf("MA2972 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d", lane, p, m, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
				}
			}
			ma2969SingleLookup.Store(false)
			ma2972Share.Store(false)
			if tree0 != grouptree() {
				t.Fatal("scan mutated ext4 group tree", lane)
			}
		}()
	}
	t.Logf("MA2972 complete signed=%d", signed)
}
