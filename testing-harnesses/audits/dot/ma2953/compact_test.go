package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2953PortfolioRepack(t *testing.T) {
	const n = 12000
	root := os.Getenv("MA2953_ROOT")
	if !filepath.IsAbs(root) {
		t.Fatal("need explicit absolute private fixture root")
	}
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 || agTargetBytes != 1<<20 || !agWanted {
		t.Fatal("need native ext4 default groups")
	}
	if os.Getenv("MA2953_ACTION") == "seed" {
		seed := filepath.Join(root, "seed")
		s, e := OpenStore(seed)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("audit"))
		refs := make([][32]byte, n)
		bodyFor := func(i int) []byte { return genRandomBytes(int64(2953000+i), 1024) }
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
		t.Log("MA2953 seed complete objects=12000")
		return
	}
	lane, arm := os.Getenv("MA2953_LANE"), os.Getenv("MA2953_ARM")
	pair := os.Getenv("MA2953_PAIR")
	keyFor := func(i int) string { return fmt.Sprintf("o/%07d", i) }
	bodyFor := func(i int) []byte { return genRandomBytes(int64(2953000+i), 1024) }
	from := filepath.Join(root, "seed")
	if lane == "partial" {
		from = filepath.Join(root, "deletion-seed")
	}
	clone, e := os.MkdirTemp(root, "case.")
	mustOK(t, e)
	defer os.RemoveAll(clone)
	mustOK(t, os.CopyFS(clone, os.DirFS(from)))
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, w := df72CPU(), time.Now()
	r, e := repackStore(clone, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50})
	cpu, wall := df72CPU()-c, time.Since(w)
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	if !r.LiveSetOK || r.RecordGroups == nil || (lane == "partial" && (r.PacksSelected == 0 || r.PacksWritten == 0)) || (lane == "all-live" && r.PacksSelected != 0) {
		t.Fatal("wrong actual native re-pack geometry", lane, r)
	}
	ptr := r.RecordGroups
	receipt, e := json.Marshal(struct {
		Groups                           AGReport
		Picked, Removed, Written, Copied int
		Read, Del, Out                   int64
	}{*ptr, r.PacksSelected, r.PacksDeleted, r.PacksWritten, r.RecordsCopied, r.BytesRead, r.BytesDeleted, r.BytesWritten})
	mustOK(t, e)
	signed := 0
	if pair == "0" {
		v, e := openStore(clone, false, nsCheckpointDefault())
		mustOK(t, e)
		srv, signer := newTestServerAndSignerFor(t, v)
		for j := range 36 {
			i := (j*911 + 79) % n
			for lane == "partial" && (i/512)%2 == 0 && i%5 != 0 {
				i = (i + 1) % n
			}
			req, path, q := mustAuthTestRequest("GET", "/audit/"+keyFor(i), nil)
			req.Header.Set("Range", "bytes=3-514")
			signTestRequest(t, req, signer, path, q, nil, time.Now(), nil)
			dst := httptest.NewRecorder()
			srv.ServeHTTP(dst, req)
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), bodyFor(i)[3:515]) {
				t.Fatal("changed portfolio Repack signed bytes", lane, arm, i, dst.Code)
			}
			signed++
		}
		mustOK(t, v.Close())
	}
	t.Logf("MA2953 lane=%s pair=%s arm=%s cpu=%d wall=%d alloc=%d mallocs=%d picked=%d written=%d signed=%d report=%x group=%s packs=%s", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, r.PacksSelected, r.PacksWritten, signed, sha256.Sum256(receipt), hashTree(t, filepath.Join(clone, "bodies", "groups")), hashDirs(t, clone, "packs"))
}
