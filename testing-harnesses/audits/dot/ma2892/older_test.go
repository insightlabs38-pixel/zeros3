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
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2892Body(i int) []byte {
	var p [256]byte
	binary.LittleEndian.PutUint64(p[:8], uint64(i))
	for j := 8; j < len(p); j++ {
		p[j] = byte((j*29 + i*37) & 255)
	}
	return p[:]
}
func TestMA2892NativeRepeatedGroupHistory(t *testing.T) {
	const keys = 64
	const generations = 384
	parent, e := os.MkdirTemp(filepath.Join("..", "tmp"), "older-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(parent)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(parent, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	root := filepath.Join(parent, "seed")
	st, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, st.CreateBucket("audit"))
	ids := make([][32]byte, keys)
	records := make([]authRecord, keys)
	for i := range keys {
		key := fmt.Sprintf("k/%04d", i)
		body := ma2892Body(i)
		ids[i] = sha256.Sum256(body)
		_, e := st.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		r, _, e := st.HeadObject("audit", key)
		mustOK(t, e)
		m, e := st.readVerifiedManifest(r.manifestUUID, r.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		records[i] = authRecord{SHA: ids[i], Size: m.TotalLength, Form: authFormPin, Pieces: pieces}
	}
	for gen := 1; gen <= generations; gen++ {
		for i := range records {
			next := records[i]
			next.Gen = uint64(gen)
			mustOK(t, st.authPublish(&next))
		}
	}
	dir := st.agDir()
	mustOK(t, st.Close())
	source := hashTree(t, dir)
	z, e := openStore(root, false, nsCheckpointDefault())
	mustOK(t, e)
	type state struct {
		win   map[[32]byte]agLoc
		older map[[32]byte][]uint64
		live  map[uint64]int64
		raw   int
	}
	capture := func(dedup bool) state {
		ma2892UniqueOlder.Store(dedup)
		a := &z.auth.ag
		a.mu.Lock()
		defer a.mu.Unlock()
		mustOK(t, z.agReloadLocked())
		x := state{win: map[[32]byte]agLoc{}, older: map[[32]byte][]uint64{}, live: map[uint64]int64{}}
		a.each(func(k [32]byte, v agLoc) { x.win[k] = v })
		for k, v := range a.older {
			x.raw += len(v)
			w := slices.Clone(v)
			slices.Sort(w)
			x.older[k] = slices.Compact(w)
		}
		for k, g := range a.groups {
			x.live[k] = g.live
		}
		return x
	}
	x, y := capture(false), capture(true)
	if len(x.win) != keys || len(x.live) < 2 || x.raw <= y.raw || !reflect.DeepEqual(x.win, y.win) || !reflect.DeepEqual(x.older, y.older) || !reflect.DeepEqual(x.live, y.live) {
		t.Fatal("wrong native older membership/shape", len(x.win), len(x.live), x.raw, y.raw)
	}
	t.Logf("MA2892 native groups=%d older-stock=%d older-dedup=%d exact-keys=%d", len(x.live), x.raw, y.raw, len(x.win))
	for pair := range 7 {
		for order := range 2 {
			candidate := (pair+order)%2 == 1
			ma2892UniqueOlder.Store(candidate)
			arm := "stock"
			if candidate {
				arm = "set"
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			for range 12 {
				ag := &z.auth.ag
				ag.mu.Lock()
				e := z.agReloadLocked()
				n := ag.decided()
				ag.mu.Unlock()
				mustOK(t, e)
				if n != keys {
					t.Fatal("wrong replay membership", n)
				}
			}
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&b)
			t.Logf("MA2892 lane=hot pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
	mustOK(t, z.Close())
	if got := hashTree(t, dir); got != source {
		t.Fatal("read-only compare changed groups", got)
	}
	var compactHash string
	var compactReport AGReport
	for i := range 2 {
		ma2892UniqueOlder.Store(i == 1)
		dst := filepath.Join(parent, fmt.Sprintf("compact-%d", i))
		mustOK(t, os.CopyFS(dst, os.DirFS(root)))
		v, e := OpenStore(dst)
		mustOK(t, e)
		mustOK(t, v.authRetireMany(ids[:16], false))
		rep, e := v.agCompact(false)
		mustOK(t, e)
		if rep.Compacted == 0 {
			t.Fatal("did not compact a native group")
		}
		svr, signer := newTestServerAndSignerFor(t, v)
		for i := range keys {
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/k/%04d", i), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			r := httptest.NewRecorder()
			svr.ServeHTTP(r, req)
			if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), ma2892Body(i)[7:71]) {
				t.Fatal("signed survivor mismatch", i, r.Code)
			}
		}
		vdir := v.agDir()
		mustOK(t, v.Close())
		h := hashTree(t, vdir)
		if i == 0 {
			compactHash = h
			compactReport = rep
		} else if h != compactHash || !reflect.DeepEqual(rep, compactReport) {
			t.Fatal("native compaction differs", h, compactHash, rep, compactReport)
		}
	}
	ma2892UniqueOlder.Store(false)
	t.Logf("MA2892 exact signed=128 compacted=%d group-tree=%s", compactReport.Compacted, compactHash)
}
