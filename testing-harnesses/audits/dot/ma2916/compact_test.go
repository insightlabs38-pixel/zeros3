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

func ma2916Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}

func TestMA2916NativeTailReads(t *testing.T) {
	ma2916WindowExact(t)
	const n = 9600
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "tail-suffix-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 || agTargetBytes != 1<<20 || !agWanted {
		t.Fatal("require ext4 and native group target")
	}
	owner, e := OpenStore(dir)
	mustOK(t, e)
	defer owner.Close()
	mustOK(t, owner.CreateBucket("audit"))
	recs := make([]authRecord, n)
	for i := range n {
		body := ma2916Body(i)
		key := fmt.Sprintf("o/%07d", i)
		_, e := owner.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := owner.HeadObject("audit", key)
		mustOK(t, e)
		m, e := owner.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		recs[i] = authRecord{SHA: sha256.Sum256(body), Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: pieces}
		mustOK(t, owner.authPublish(&recs[i]))
	}
	var peer [2]*Store
	for i := range peer {
		p, e := openStore(dir, false, nsCheckpointDefault())
		mustOK(t, e)
		mustOK(t, p.agRefresh())
		peer[i] = p
		defer p.Close()
		if len(p.auth.ag.groups) != 1 || p.auth.ag.groups[p.auth.ag.last].sealed {
			t.Fatal("wanted only one mostly-full active group")
		}
	}
	defer ma2916Suffix.Store(false)
	const perPair = 64
	for pair := range 7 {
		var cpu, wall [2]time.Duration
		var cb, ab, mn [2]int64
		runtime.GC()
		for i := range perPair {
			k := (pair*421 + i*127) % n
			recs[k].Gen++
			ma2916Suffix.Store(false)
			mustOK(t, owner.authPublish(&recs[k]))
			for order := range 2 {
				j := (pair + i + order) % 2
				ma2916Suffix.Store(j == 1)
				ma2916TailBytes.Store(0)
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				e := peer[j].agRefresh()
				cpu[j] += df72CPU() - c
				wall[j] += time.Since(w)
				runtime.ReadMemStats(&z)
				mustOK(t, e)
				cb[j] += ma2916TailBytes.Load()
				ab[j] += int64(z.TotalAlloc - a.TotalAlloc)
				mn[j] += int64(z.Mallocs - a.Mallocs)
				rec, e := peer[j].authLoad(recs[k].SHA)
				mustOK(t, e)
				if rec == nil || rec.Gen != recs[k].Gen {
					t.Fatal("peer stale deciding generation", pair, i, j)
				}
			}
		}
		for j, arm := range []string{"stock", "suffix"} {
			t.Logf("MA2916 lane=external pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d read=%d", pair, arm, cpu[j].Nanoseconds(), wall[j].Nanoseconds(), ab[j], mn[j], cb[j])
		}
	}
	ma2916Suffix.Store(false)
	frames := make([][]byte, 1800)
	for i := range frames {
		k := (i*31 + 15) % n
		recs[k].Gen++
		b, e := recs[k].marshal()
		mustOK(t, e)
		frames[i] = agFrame(agRecordFrame, b)
	}
	// Same production batching mechanics, trusted in-order generated records.
	owner.auth.pubMu.Lock()
	e = owner.agAppend(frames, nil)
	owner.auth.pubMu.Unlock()
	mustOK(t, e)
	var sig int
	for i, p := range peer {
		ma2916Suffix.Store(i == 1)
		mustOK(t, p.agRefresh())
		if len(p.auth.ag.groups) < 2 {
			t.Fatal("never reached native rollover", i)
		}
		if i == 1 && (!reflect.DeepEqual(peer[0].auth.ag.win, p.auth.ag.win) || !reflect.DeepEqual(peer[0].auth.ag.older, p.auth.ag.older) || !reflect.DeepEqual(peer[0].auth.ag.groups[peer[0].auth.ag.last].ents, p.auth.ag.groups[p.auth.ag.last].ents)) {
			t.Fatal("tail/index differed after rollover")
		}
		svr, signer := newTestServerAndSignerFor(t, p)
		for j := range 64 {
			k := (j*307 + 97) % n
			rec, e := p.authLoad(recs[k].SHA)
			mustOK(t, e)
			if rec == nil || rec.Gen != recs[k].Gen {
				t.Fatal("wrong post-rollover record", k)
			}
			req, pth, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", k), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, pth, q, nil, time.Now(), nil)
			out := httptest.NewRecorder()
			svr.ServeHTTP(out, req)
			if out.Code != http.StatusPartialContent || !bytes.Equal(out.Body.Bytes(), ma2916Body(k)[7:71]) {
				t.Fatal("signed bytes changed", i, k, out.Code)
			}
			sig++
		}
	}
	t.Logf("MA2916 complete exact signed=%d updates=%d groups=%d", sig, 7*perPair, len(peer[1].auth.ag.groups))
}

// Compare damage/torn-end offsets in ordinary interrupted-append shapes.
func ma2916WindowExact(t *testing.T) {
	const seq = 3
	var id [32]byte
	id[0] = 7
	first := agTomb(id, 1)
	start := append(agHeader(seq), first...)
	base := int64(len(start))
	id[0] = 8
	a := agTomb(id, 2)
	id[0] = 9
	b := agTomb(id, 3)
	interrupted := append(bytes.Clone(a), b[:len(b)-1]...)
	afterGap := append([]byte{0, 0, 0}, b...)
	withSeal := append(bytes.Clone(a), agFrame(agSealFrame, []byte{0})...)
	for _, tail := range [][]byte{nil, a, interrupted, afterGap, withSeal} {
		orig := append(bytes.Clone(start), tail...)
		u, x, s, d := agScan(orig, seq, base)
		v, y, r, e := ma2916ScanWindow(tail, seq, base)
		if x != y || s != r || !reflect.DeepEqual(u, v) || !reflect.DeepEqual(d, e) {
			t.Fatal("suffix differs in framing or absolute offsets", len(tail), x, y, s, r, d, e)
		}
	}
}
