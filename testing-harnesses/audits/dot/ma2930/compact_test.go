package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2930FullRepack(t *testing.T) {
	const n = 12000
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "whole-repack-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 || agTargetBytes != 1<<20 || !agWanted {
		t.Fatal("needs ext4 default groups")
	}
	seed := filepath.Join(root, "seed")
	s, e := OpenStore(seed)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	refs := make([][32]byte, n)
	bodyFor := func(i int) []byte { return genRandomBytes(int64(2930000+i), 1024) }
	keyFor := func(i int) string { return fmt.Sprintf("o/%07d", i) }
	for i := range n {
		b := bodyFor(i)
		key := keyFor(i)
		_, e := s.PutObject("audit", key, b, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := s.HeadObject("audit", key)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		ps, e := chunkPieces(m)
		mustOK(t, e)
		refs[i] = sha256.Sum256(b)
		mustOK(t, s.authPublish(&authRecord{SHA: refs[i], Form: authFormPin, Gen: 1, Size: m.TotalLength, Pieces: ps}))
		if i%512 == 511 {
			s.sealSegments()
		}
	}
	s.sealSegments()
	if len(s.packSnap().packs) < 8 {
		t.Fatal("ordinary small-object ingest did not create the planned physical pack inventory")
	}
	mustOK(t, s.Close())
	deadSeed := filepath.Join(root, "deletion-seed")
	mustOK(t, os.CopyFS(deadSeed, os.DirFS(seed)))
	s, e = OpenStore(deadSeed)
	mustOK(t, e)
	deleted := make([]bool, n)
	var retire [][32]byte
	for i := range n {
		if (i/512)%2 == 0 && i%5 != 0 {
			mustOK(t, s.DeleteObject("audit", keyFor(i)))
			deleted[i] = true
			retire = append(retire, refs[i])
		}
	}
	mustOK(t, s.authRetireMany(retire, false))
	keep := 0
	prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "audit", KeepLast: &keep})
	mustOK(t, e)
	mustOK(t, s.ApplyHistoryPrune(&prune))
	s.sealSegments()
	mustOK(t, s.Close())
	sig := 0
	for _, lane := range []string{"all-live", "partial"} {
		from := seed
		if lane == "partial" {
			from = deadSeed
		}
		var packTree, groupTree string
		type counts struct {
			groups                           AGReport
			picked, removed, written, copied int
			read, del, out                   int64
		}
		var baseline counts
		for pair := range 7 {
			for order := range 3 {
				mode := (pair + order) % 3
				arm := []string{"stock", "regroup", "both"}[mode]
				ma2924Selective.Store(mode > 0)
				listMode := uint32(0)
				if mode == 2 {
					listMode = 2
				}
				ma2926Mode.Store(listMode)
				clone := filepath.Join(root, "working")
				mustOK(t, os.RemoveAll(clone))
				mustOK(t, os.CopyFS(clone, os.DirFS(from)))
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				r, e := repackStore(clone, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50})
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				mustOK(t, e)
				if !r.LiveSetOK || r.RecordGroups == nil || (lane == "partial" && (r.PacksSelected == 0 || r.PacksWritten == 0)) ||
					(lane == "all-live" && r.PacksSelected != 0) {
					t.Fatal("full repack did not exercise chosen geometry", lane, r)
				}
				snapshot := counts{*r.RecordGroups, r.PacksSelected, r.PacksDeleted, r.PacksWritten, r.RecordsCopied, r.BytesRead, r.BytesDeleted, r.BytesWritten}
				p := hashDirs(t, clone, "packs")
				g := hashTree(t, filepath.Join(clone, "bodies", "groups"))
				if pair == 0 && order == 0 {
					packTree, groupTree, baseline = p, g, snapshot
				} else if p != packTree || g != groupTree || !reflect.DeepEqual(baseline, snapshot) {
					t.Fatal("native replacement or report changed", lane, arm, p, g, snapshot, baseline)
				}
				if pair == 0 {
					v, e := openStore(clone, false, nsCheckpointDefault())
					mustOK(t, e)
					svr, signer := newTestServerAndSignerFor(t, v)
					for j := range 36 {
						i := (j*911 + 79) % n
						for lane == "partial" && deleted[i] {
							i = (i + 1) % n
						}
						req, path, q := mustAuthTestRequest("GET", "/audit/"+keyFor(i), nil)
						req.Header.Set("Range", "bytes=3-514")
						signTestRequest(t, req, signer, path, q, nil, time.Now(), nil)
						dst := httptest.NewRecorder()
						svr.ServeHTTP(dst, req)
						if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), bodyFor(i)[3:515]) {
							t.Fatal("signed repacked bytes changed", lane, arm, i, dst.Code)
						}
						sig++
					}
					mustOK(t, v.Close())
				}
				t.Logf("MA2930 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d picked=%d written=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, r.PacksSelected, r.PacksWritten)
			}
		}
		t.Logf("MA2930 exact lane=%s pack-tree=%s group-tree=%s picked=%d written=%d", lane, packTree, groupTree, baseline.picked, baseline.written)
	}
	ma2924Selective.Store(false)
	ma2926Mode.Store(0)
	t.Logf("MA2930 complete signed=%d", sig)
}
