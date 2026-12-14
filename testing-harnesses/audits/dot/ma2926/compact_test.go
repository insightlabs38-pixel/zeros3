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
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2926Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2926NativeListing(t *testing.T) {
	const n = 24000
	const loose = 64
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "list-authority-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 || !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("default grouping and ext4 required")
	}
	root := filepath.Join(dir, "store")
	owner, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, owner.CreateBucket("audit"))
	rec := make([]authRecord, n+loose)
	for i := range rec {
		b := ma2926Body(i)
		key := fmt.Sprintf("o/%07d", i)
		_, e := owner.PutObject("audit", key, b, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := owner.HeadObject("audit", key)
		mustOK(t, e)
		m, e := owner.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		rec[i] = authRecord{SHA: sha256.Sum256(b), Form: authFormPin, Size: m.TotalLength, Gen: 1, Pieces: pieces}
		if i < n {
			mustOK(t, owner.authPublish(&rec[i]))
		}
	}
	authdir, groupdir := owner.authDir(), owner.agDir()
	mustOK(t, owner.Close())
	grouped := filepath.Join(dir, "grouped-seed")
	mustOK(t, os.CopyFS(grouped, os.DirFS(authdir)))
	makeLoose := func(dest string, i int) {
		r := &rec[i]
		h := fmt.Sprintf("%x", r.SHA)
		base := filepath.Join(dest, h[:2])
		mustOK(t, os.MkdirAll(base, 0755))
		b, e := r.marshal()
		mustOK(t, e)
		mustOK(t, os.WriteFile(filepath.Join(base, h+".body"), b, 0644))
	}
	defer ma2926Mode.Store(0)
	var signed int
	for _, lane := range []string{"grouped", "mixed", "tombs"} {
		mustOK(t, os.RemoveAll(authdir))
		mustOK(t, os.CopyFS(authdir, os.DirFS(grouped)))
		if lane == "mixed" {
			for i := 0; i < loose; i++ {
				makeLoose(authdir, i+1)
				makeLoose(authdir, n+i)
			}
		}
		s, e := OpenStore(root)
		mustOK(t, e)
		if lane == "tombs" {
			var retire [][32]byte
			for i := range n {
				if i%10 != 0 {
					retire = append(retire, rec[i].SHA)
				}
			}
			mustOK(t, s.authRetireMany(retire, false))
			for i := range loose {
				makeLoose(authdir, i+1)
				makeLoose(authdir, n+i)
			}
			old, e := s.authLoad(rec[1].SHA)
			mustOK(t, e)
			if old != nil {
				t.Fatal("retired group did not shadow its loose fixture")
			}
		}
		tree := hashTree(t, groupdir)
		ma2926Mode.Store(0)
		want, e := s.authFiles()
		mustOK(t, e)
		expected := n
		if lane == "mixed" {
			expected += loose
		}
		if lane == "tombs" {
			expected = n/10 + loose
		}
		if len(want) != expected {
			t.Fatal("native list shape wrong", lane, len(want), expected)
		}
		for pair := range 7 {
			for order := range 3 {
				mode := uint32((pair + order) % 3)
				arm := []string{"stock", "lean", "counted"}[mode]
				ma2926Mode.Store(mode)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				var got [][32]byte
				for range 5 {
					got, e = s.authFiles()
					mustOK(t, e)
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&b)
				if !slices.Equal(got, want) {
					t.Fatal("group listing changed under tombs/loose overlap", lane, arm)
				}
				t.Logf("MA2926 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d keys=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(got))
			}
		}
		svr, signer := newTestServerAndSignerFor(t, s)
		for j := range 48 {
			k := (j*499 + 31) % n
			if lane == "tombs" {
				k = k / 10 * 10
			}
			if lane != "grouped" && j%2 == 0 {
				k = n + j%loose
			}
			r, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", k), nil)
			r.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, r, signer, p, q, nil, time.Now(), nil)
			dst := httptest.NewRecorder()
			svr.ServeHTTP(dst, r)
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2926Body(k)[7:71]) {
				t.Fatal("changed signed survivor", lane, k, dst.Code)
			}
			signed++
		}
		if hashTree(t, groupdir) != tree {
			t.Fatal("listing changed grouped files", lane)
		}
		mustOK(t, s.Close())
	}
	t.Logf("MA2926 complete exact signed=%d", signed)
}
