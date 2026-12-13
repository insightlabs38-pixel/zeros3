package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const ma2761N = 1536

func ma2761Key(i int) string  { return fmt.Sprintf("k%04d", i) }
func ma2761Body(i int) []byte { return b4Body(610000+i, 64) }

func TestMA2761BuildPinFixture(t *testing.T) {
	dir := os.Getenv("MA2761_BUILD")
	if dir == "" {
		t.Skip("paired native pin fixture only")
	}
	g1CDCSpecific(t, "prepare actual short-object chunk pins before grouped migration")
	b9Grouped(t, 16<<10)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	l := &authLab{t: t, dir: dir, want: map[string][]byte{}}
	l.open()
	defer l.close()
	mustOK(t, l.s.CreateBucket("b"))
	for i := 0; i < ma2761N; i++ {
		l.put(ma2761Key(i), ma2761Body(i))
	}
	mustOK(t, l.s.ensureAuthFormat())
	for i := 0; i < ma2761N; i++ {
		d := ma2761Body(i)
		di := sha256.Sum256(d)
		m := l.man(ma2761Key(i))
		ps, e := chunkPieces(m)
		mustOK(t, e)
		if len(ps) != 1 {
			t.Fatal("fixture is not a short one-piece pin", i, len(ps))
		}
		r := authRecord{SHA: di, Size: int64(len(d)), Gen: 1, Form: authFormPin, Pieces: ps}
		mustOK(t, l.s.authPublish(&r))
	}
	if n := len(b9Groups(t, dir)); n < 8 {
		t.Fatal("fixture did not produce full groups", n)
	}
	k, e := l.s.authFiles()
	mustOK(t, e)
	if len(k) != ma2761N {
		t.Fatal("wrong authority roster", len(k))
	}
	l.verifyOK("real short-object pin seed")
	l.close()
	t.Logf("MA2761 seed live=%d groups=%d", ma2761N, len(b9Groups(t, dir)))
}

func TestMA2761ActualPinMaintenance(t *testing.T) {
	src := os.Getenv("MA2761_FIXTURE")
	mode := os.Getenv("MA2761_SHAPE")
	if src == "" {
		t.Skip("paired native pin fixture only")
	}
	b9Grouped(t, 16<<10)
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", src, dir).Run())
	s := b4OpenMaint(t, dir)
	defer s.Close()
	keep := func(i int) bool { return mode != "retire" || i%5 != 0 }
	if mode == "retire" {
		for i := 0; i < ma2761N; i++ {
			if !keep(i) {
				mustOK(t, s.DeleteObject("b", ma2761Key(i)))
			}
		}
		b4Prune(t, s)
	}
	o := b4Opts()
	o.Repack = false
	o.RecompressRaw = false
	o.MaxRewriteBytes = 0
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, start := df72CPU(), time.Now()
	var copied int64
	var groups, dropped int
	for i := 0; i < 3; i++ {
		r, e := s.maintainOnline(context.Background(), o)
		mustOK(t, e)
		if r.Deferred != "" {
			t.Fatal("unexpected deferral", r.Deferred)
		}
		if g := r.RecordGroups; g != nil {
			copied += g.BytesCopied
			groups += g.Compacted
			dropped += g.TombsDropped
		}
	}
	dt, cpu := time.Since(start), df72CPU()-c0
	runtime.ReadMemStats(&b)
	arm := os.Getenv("MA2761_ARM")
	if mode == "live" && ((arm == "guard" && (copied != 0 || groups != 0)) || (arm == "owner" && (copied == 0 || groups == 0))) {
		t.Fatal("did not reproduce actual live-only behavior", arm, copied, groups)
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	ok, e := re.Verify(true)
	mustOK(t, e)
	if !ok.OK() {
		t.Fatal("deep verification", ok.Issues)
	}
	server, signer := newTestServerAndSignerFor(t, re)
	h := sha256.New()
	n, signed := 0, 0
	for i := 0; i < ma2761N; i++ {
		key := ma2761Key(i)
		_, d, e := re.GetObject("b", key)
		if !keep(i) {
			if e == nil {
				t.Fatal("retired key became visible", key)
			}
			continue
		}
		want := ma2761Body(i)
		if e != nil || !bytes.Equal(d, want) {
			t.Fatal("live short object changed", key, e)
		}
		n++
		io.WriteString(h, key)
		h.Write(d)
		if i%37 == 0 {
			req, rawPath, q := mustAuthTestRequest("GET", "/b/"+key, nil)
			req.Header.Set("Range", "bytes=3-30")
			signTestRequest(t, req, signer, rawPath, q, nil, time.Now(), nil)
			w := httptest.NewRecorder()
			server.ServeHTTP(w, req)
			if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), want[3:31]) {
				t.Fatal("signed range altered", key, w.Code)
			}
			signed++
		}
	}
	var gpBytes int64
	gFiles := b9Groups(t, dir)
	for _, p := range gFiles {
		v, e := os.Stat(p)
		mustOK(t, e)
		gpBytes += v.Size()
	}
	t.Logf("MA2761 shape=%s arm=%s pair=%s elapsed_ns=%d cpu_ns=%d alloc=%d copied=%d moved_groups=%d dropped=%d groups=%d group_bytes=%d retained=%d signed=%d sha256=%x",
		mode, arm, os.Getenv("MA2761_PAIR"), dt.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, copied, groups, dropped, len(gFiles), gpBytes, n, signed, h.Sum(nil))
}
