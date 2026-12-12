//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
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

func ma2096CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2096SignedArchivePieceFanout(t *testing.T) {
	defer ma2088Mode.Store(0)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "zstd-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("official release source required")
	}
	files := lr651Tar(t, paths[3])
	var names []string
	for k, data := range files {
		if len(data) >= 64<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("valid public source")
	}
	sample := files[names[0]]
	const frames, litN, copyN = 24, 32 << 10, 256
	src := [][]byte{slices.Clone(sample[:copyN])}
	target := make([]byte, 0, frames*(litN+copyN))
	var ops []xdOp
	for i := range frames {
		ops = append(ops, xdOp{base: 0, tpos: int64(len(target)), n: copyN})
		target = append(target, src[0]...)
		lit := slices.Clone(sample[(i%2)*litN : (i%2+1)*litN])
		lit[0] ^= byte(i)
		ops = append(ops, xdOp{base: -1, tpos: int64(len(target)), n: litN, lit: lit})
		target = append(target, lit...)
	}
	sum := sha256.Sum256(target)
	options := xdEncOpts{span: litN + copyN, coding: true}
	envelope, refs, e := xdEncodeOpsPol(df16Srcs(src), ops, target, sum, options)
	if e != nil || len(refs) != 1 {
		t.Fatal("native envelope", e)
	}
	restored, e := df16EngineDecode(envelope, src)
	if e != nil || !bytes.Equal(restored, target) {
		t.Fatal("proven native bytes", e)
	}
	for shape, pieces := range []int{16, 64, 128, 256, 1024} {
		t.Run(fmt.Sprintf("pieces-%d", pieces), func(t *testing.T) {
			l := newAuthLab(t)
			l.put("target", target)
			bsha, e := g1Pin(l.s, src[0])
			if e != nil || bsha != refs[0].SHA {
				t.Fatal("pinned exact base", e)
			}
			rec := &authRecord{SHA: sum, Size: int64(len(target)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
			for i := range pieces {
				part := envelope[i*len(envelope)/pieces : (i+1)*len(envelope)/pieces]
				d, e := l.s.casWrite(part)
				if e != nil || len(part) == 0 {
					t.Fatal("ordinary verified payload piece", e)
				}
				rec.Pieces = append(rec.Pieces, authPiece{d, int64(len(part))})
			}
			if e := l.s.authPublish(rec); e != nil {
				t.Fatal(e)
			}
			l.verifyOK("published ordinary complete delta")
			for pair := range 5 {
				for arm := range 2 {
					use := (shape+pair+arm)%2 != 0
					if use {
						ma2088Mode.Store(3)
					} else {
						ma2088Mode.Store(0)
					}
					l.close()
					l.open()
					service, sig := newTestServerAndSignerFor(t, l.s)
					server := httptest.NewServer(service)
					check := func(k int) {
						off := int64(((k%3)+4)*(litN+copyN) + 123)
						hdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)}
						resp := doSignedRequest(t, server.Client(), server.URL, sig, http.MethodGet, "/b/target", nil, hdr)
						b, e := io.ReadAll(resp.Body)
						resp.Body.Close()
						if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(b, target[off:off+4096]) {
							t.Fatal("exact signed range", resp.StatusCode, e)
						}
					}
					for i := range 9 {
						check(i)
					}
					hit0 := l.s.xdprogs.stats().Hits
					runtime.GC()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, start := ma2096CPU(t), time.Now()
					for i := range 18 {
						check(i)
					}
					cpu, wall := ma2096CPU(t)-c, time.Since(start)
					runtime.ReadMemStats(&b)
					hits := l.s.xdprogs.stats().Hits - hit0
					server.Close()
					if hits != 18 {
						t.Fatal("expected warm native program reuse", hits)
					}
					t.Logf("MA2096 row pieces=%d pair=%d candidate=%t signed=18 hits=%d cpu=%d wall=%d alloc=%d", pieces, pair, use, hits, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
