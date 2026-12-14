package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func ma2920Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*29 + k*37) & 255)
	}
	return b[:]
}

func ma2920Blocks(t *testing.T, dir string) int64 {
	files, e := os.ReadDir(dir)
	mustOK(t, e)
	var b int64
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		x, e := f.Info()
		mustOK(t, e)
		b += x.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return b
}

func TestMA2920ReclaimDeadline(t *testing.T) {
	const n = 24000
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "deadline-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 || agTargetBytes != 1<<20 || !agWanted {
		t.Fatal("require default groups and ext4")
	}
	root := filepath.Join(dir, "store")
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	initial := make([]authRecord, n)
	for i := range n {
		body := ma2920Body(i)
		key := fmt.Sprintf("o/%07d", i)
		_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := s.HeadObject("audit", key)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		initial[i] = authRecord{SHA: sha256.Sum256(body), Size: m.TotalLength, Form: authFormPin, Gen: 1, Pieces: pieces}
		mustOK(t, s.authPublish(&initial[i]))
	}
	gd := s.agDir()
	mustOK(t, s.Close())
	gold := hashTree(t, gd)
	backup := filepath.Join(dir, "backup")
	mustOK(t, os.CopyFS(backup, os.DirFS(gd)))
	var checks int
	defer ma2920Mode.Store(0)
	traces := []struct {
		name, lane string
		updates    int
	}{
		{"spread-busy", "spread", 1300}, {"stable-sparse", "stable", 240},
		{"rotating-busy", "rotating", 1300}, {"rotating-sparse", "rotating", 180},
	}
	for _, trace := range traces {
		lane := trace.lane
		for mode := range 3 {
			modeName := []string{"stock", "static32", "deadline2"}[mode]
			ma2920Mode.Store(int64(mode))
			ma2920Clock.Store(0)
			ma2920Expired.Store(0)
			ma2920Pending = nil
			mustOK(t, os.RemoveAll(gd))
			mustOK(t, os.CopyFS(gd, os.DirFS(backup)))
			if hashTree(t, gd) != gold {
				t.Fatal("group seed changed")
			}
			v, e := OpenStore(root)
			mustOK(t, e)
			gen := make([]uint64, n)
			for i := range gen {
				gen[i] = 1
			}
			var copied, prev int64
			for epoch := range 14 {
				ma2920Clock.Store(int64(epoch))
				if epoch == 4 {
					mustOK(t, v.Close())
					v, e = OpenStore(root)
					mustOK(t, e)
				}
				if epoch < 8 {
					for j := range trace.updates {
						i := (j*503 + epoch*67) % n
						if lane == "stable" {
							i = (j*17 + epoch*11) % 512
						}
						if lane == "rotating" {
							i = ((epoch/3)*5301 + (j*17+epoch*11)%512) % n
						}
						gen[i]++
						next := initial[i]
						next.Gen = gen[i]
						mustOK(t, v.authPublish(&next))
					}
				}
				pre := ma2920Blocks(t, gd)
				rep, e := v.agCompact(false)
				mustOK(t, e)
				copied += rep.BytesCopied
				post := ma2920Blocks(t, gd)
				t.Logf("MA2920 lane=%s policy=%s epoch=%d copied=%d compacted=%d allocated_before=%d allocated_after=%d tombs_dropped=%d", trace.name, modeName, epoch, rep.BytesCopied, rep.Compacted, pre, post, rep.TombsDropped)
				if epoch == 7 {
					prev = copied
				}
			}
			var retire [][32]byte
			for i := 0; i < n; i += 21 {
				retire = append(retire, initial[i].SHA)
				gen[i] = 0
			}
			mustOK(t, v.authRetireMany(retire, false))
			rep, e := v.agCompact(false)
			mustOK(t, e)
			mustOK(t, v.Close())
			v, e = openStore(root, false, nsCheckpointDefault())
			mustOK(t, e)
			mustOK(t, v.agRefresh())
			for i, w := range gen {
				outcome, e := v.authLoad(initial[i].SHA)
				mustOK(t, e)
				if (w == 0 && outcome != nil) || (w != 0 && (outcome == nil || outcome.Gen != w || outcome.SHA != initial[i].SHA)) {
					t.Fatal("stored history drift", trace.name, modeName, i, w, outcome)
				}
			}
			v.auth.ag.mu.RLock()
			tombs := 0
			v.auth.ag.each(func(_ [32]byte, l agLoc) {
				if l.kind == agTombFrame {
					tombs++
				}
			})
			v.auth.ag.mu.RUnlock()
			svr, signer := newTestServerAndSignerFor(t, v)
			for j := range 48 {
				i := (j*773 + 53) % n
				req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
				req.Header.Set("Range", "bytes=7-70")
				signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
				dst := httptest.NewRecorder()
				svr.ServeHTTP(dst, req)
				if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2920Body(i)[7:71]) {
					t.Fatal("changed signed object", i, dst.Code)
				}
				checks++
			}
			mustOK(t, v.Close())
			t.Logf("MA2920 summary lane=%s policy=%s active_copied=%d idle_copied=%d retirement_copied=%d allocated=%d tombs=%d expired=%d", trace.name, modeName, prev, copied-prev, rep.BytesCopied, ma2920Blocks(t, gd), tombs, ma2920Expired.Load())
		}
	}
	t.Logf("MA2920 complete exact signed=%d exact-decisions=%d", checks, 12*n)
}
