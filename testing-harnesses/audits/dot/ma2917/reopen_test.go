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

func ma2917Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2917AuthoritySeals(t *testing.T) {
	for _, size := range []int64{1 << 20, 64 << 10} {
		t.Run(fmt.Sprint(size>>10), func(t *testing.T) {
			b9Grouped(t, size)
			ma2917Full(t, size)
		})
	}
}

func ma2917Full(t *testing.T, target int64) {
	const n = 24000
	if !agWanted || agTargetBytes != target {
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
	t.Logf("MA2917 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2917Body(i)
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
	groupDir := live.agDir()
	mustOK(t, live.Close())

	before := hashTree(t, groupDir)
	if target == 1<<20 && before != "f3231c4ce2099342304cb4d45790ab6c48718885a72dc0db8bce1bb17aa9606e" {
		t.Fatal("real grouped baseline changed", before)
	}
	var want map[[32]byte]agSlot
	var old map[[32]byte][]uint64
	for pair := range 7 {
		for order := range 2 {
			candidate := (pair+order)%2 == 1
			arm := "bundle"
			if candidate {
				arm = "scratch"
			}
			if candidate {
				ma2913Mode.Store(3)
			} else {
				ma2913Mode.Store(0)
			}
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			v, e := openStore(root, false, nsCheckpointDefault())
			mustOK(t, e)
			mustOK(t, v.agRefresh())
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			idx := &v.auth.ag
			idx.mu.RLock()
			if idx.decided() != n {
				idx.mu.RUnlock()
				t.Fatal("wrong native authority index count", idx.decided())
			}
			if target == 64<<10 && len(idx.groups) < 30 {
				idx.mu.RUnlock()
				t.Fatal("small target did not produce real many-group control", len(idx.groups))
			}
			if want == nil {
				want = make(map[[32]byte]agSlot, len(idx.win))
				for k, v := range idx.win {
					want[k] = v
				}
				old = make(map[[32]byte][]uint64, len(idx.older))
				for k, v := range idx.older {
					old[k] = append([]uint64(nil), v...)
				}
			} else if !reflect.DeepEqual(want, idx.win) || !reflect.DeepEqual(old, idx.older) {
				t.Fatal("native authority decisions or history differ")
			}
			idx.mu.RUnlock()
			svr, signer := newTestServerAndSignerFor(t, v)
			for j := range 24 {
				i := (j*499 + pair*67 + 53) % n
				req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
				req.Header.Set("Range", "bytes=7-70")
				signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
				dst := httptest.NewRecorder()
				svr.ServeHTTP(dst, req)
				if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2917Body(i)[7:71]) {
					t.Fatal("signed response differs", i)
				}
			}
			mustOK(t, v.Close())
			t.Logf("MA2917 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", target>>10, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
		}
	}
	ma2913Mode.Store(0)
	if got := hashTree(t, groupDir); got != before {
		t.Fatal("read-only reopening changed physical grouped records", got, before)
	}
	t.Logf("MA2917 exact target=%d signed=336 physical-group-tree=%s", target, before)
}
