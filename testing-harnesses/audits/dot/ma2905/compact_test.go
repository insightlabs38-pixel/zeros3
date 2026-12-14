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
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2905Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2905NativeAuthorityCompaction(t *testing.T) {
	const n = 24000
	if !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("expected native grouping defaults", agWanted, agTargetBytes)
	}
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "authority-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("ext4 fixture required, magic=%x", fs.Type)
	}
	t.Logf("MA2905 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2905Body(i)
		ids[i] = sha256.Sum256(body)
		key := fmt.Sprintf("o/%07d", i)
		_, e := live.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := live.HeadObject("audit", key)
		mustOK(t, e)
		m, e := live.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, live.authPublish(&authRecord{SHA: ids[i], Size: m.TotalLength, Gen: 1, Form: authFormPin, Pieces: chunks}))
	}

	var drop [][32]byte
	for i, k := range ids {
		if i%10 != 0 {
			drop = append(drop, k)
		}
	}
	mustOK(t, live.authRetireMany(drop, false))
	groupDir := live.agDir()
	mustOK(t, live.Close())
	backup, e := os.MkdirTemp(filepath.Join("..", "tmp"), "ma2905-groups.")
	mustOK(t, e)
	defer os.RemoveAll(backup)
	mustOK(t, os.CopyFS(backup, os.DirFS(groupDir)))
	original := hashTree(t, groupDir)
	if backupHash := hashTree(t, backup); backupHash != original {
		t.Fatal("seed groups mismatch", backupHash, original)
	}
	var expected string
	var report AGReport
	var checks int
	for pair := range 7 {
		for order := range 2 {
			candidate := (pair+order)%2 == 1
			arm := "scratch"
			if candidate {
				arm = "lazy"
			}
			ma2893Scratch.Store(true)
			ma2905LazyHistory.Store(candidate)
			ma2893Victims.Store(0)
			mustOK(t, os.RemoveAll(groupDir))
			mustOK(t, os.CopyFS(groupDir, os.DirFS(backup)))
			if got := hashTree(t, groupDir); got != original {
				t.Fatal("reclamation seed drifted", got)
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.agRefresh())
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			rep, e := s.agCompact(false)
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			mustOK(t, e)
			if rep.Compacted == 0 || ma2893Victims.Load() == 0 {
				t.Fatal("unexpected native compaction candidate scope", rep, ma2893Victims.Load())
			}
			if pair < 2 {
				svr, signer := newTestServerAndSignerFor(t, s)
				for j := range 24 {
					i := (j*499 + 53) % n
					req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
					req.Header.Set("Range", "bytes=7-70")
					signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
					dst := httptest.NewRecorder()
					svr.ServeHTTP(dst, req)
					if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2905Body(i)[7:71]) {
						t.Fatal("native signed survivor changed", arm, i, dst.Code)
					}
					checks++
				}
				if pair == 0 {
					v, e := s.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
				}
			}
			mustOK(t, s.Close())
			h := hashTree(t, groupDir)
			if expected == "" {
				expected = h
				report = rep
			} else if h != expected || !reflect.DeepEqual(rep, report) {
				t.Fatal("reclaimed group bytes/report mismatch", h, expected, rep, report)
			}
			t.Logf("MA2905 lane=ext4 pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d scratch-victims=%d", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, ma2893Victims.Load())
		}
	}
	ma2893Scratch.Store(false)
	ma2905LazyHistory.Store(false)
	t.Logf("MA2905 exact signed=%d compacted=%d reclaimed=%d copied=%d group-tree=%s", checks, report.Compacted, report.BytesReclaimed, report.BytesCopied, expected)
}
