package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type cold291Writer struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w cold291Writer) Write(b []byte) (int, error) {
	n, e := w.ResponseWriter.Write(b)
	w.n.Add(int64(n))
	return n, e
}
func (w cold291Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func TestBacklogCold291CodecHeat(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	oldDisk, oldNative, oldLocal := remoteDiskCacheBytes, nativeColdRecords, nativeColdLocal
	defer func() { remoteDiskCacheBytes, nativeColdRecords, nativeColdLocal = oldDisk, oldNative, oldLocal }()
	remoteDiskCacheBytes = 0
	nativeColdLocal = true
	var bodies [][]byte
	for _, p := range []string{"ingest84/corpus/real-cldr-crd-concat", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, p))
		if e != nil || len(raw) < 2<<20 {
			t.Fatal(e)
		}
		bodies = append(bodies, bytes.Clone(raw[:2<<20]))
	}
	for _, dense := range []bool{false, true} {
		t.Run(fmt.Sprint(dense), func(t *testing.T) {
			nativeColdRecords = dense
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			if e = dst.CreateBucket("remote-packs"); e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "AKIAZEROLOCAL291TEST", SecretAccessKey: "ZeroS3LocalOnly291FixtureTesting"}
			handler := NewServer(dst, creds, "us-east-1")
			var gets, bytesRead atomic.Int64
			// Entirely local fixture, one-millisecond controlled RTT on GETs.
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					gets.Add(1)
					time.Sleep(time.Millisecond)
					handler.ServeHTTP(cold291Writer{w, &bytesRead}, r)
				} else {
					handler.ServeHTTP(w, r)
				}
			}))
			defer ts.Close()
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, body := range bodies {
				if _, e = seal199Put(s, "b", fmt.Sprint(i), body, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			rp, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 16})
			if e != nil {
				t.Fatal(e)
			}
			packedWall := time.Since(at)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.SetWindowCache(0)
			var modes [256]int
			var packBytes int64
			for _, p := range s.packSnap().packs {
				if p.open {
					continue
				}
				inf, entries, e := verifyPackFile(p.path)
				if e != nil {
					t.Fatal(e)
				}
				packBytes += inf.size
				for _, x := range entries {
					modes[x.codec]++
				}
			}
			if packBytes == 0 || dense && modes[packCodecNative]+modes[packCodecNativeDict] == 0 {
				t.Fatal("cold codec not exercised")
			}
			t.Logf("dense=%t native_pack_bytes=%d dense_plain=%d dense_dict=%d raw=%d deflate=%d static=%d native_repack_wall=%s report=%+v", dense, packBytes, modes[packCodecNative], modes[packCodecNativeDict], modes[packCodecRaw], modes[packCodecDeflate], modes[packCodecStatic], packedWall, rp)
			op := DefaultRemoteOffloadOptions()
			op.Apply = true
			if _, e = s.remoteOffload(op); e != nil {
				t.Fatal(e)
			}
			remote := 0
			for _, p := range s.packSnap().packs {
				if remoteBodyAt(p.path) != nil {
					remote++
				}
			}
			if remote == 0 {
				t.Fatal("actual remote body missing")
			}
			rng := rand.New(rand.NewPCG(291, 17))
			offsets := make([]int64, 24)
			for i := range offsets {
				offsets[i] = rng.Int64N(int64(len(bodies[i%3])) - 4096)
			}
			for _, mode := range []string{"random", "repeat", "serial", "whole"} {
				g0, b0 := gets.Load(), bytesRead.Load()
				at := time.Now()
				count := 24
				if mode == "whole" {
					count = 3
				}
				for i := 0; i < count; i++ {
					body := bodies[i%3]
					off, n := offsets[i], int64(4096)
					if mode == "serial" {
						off = int64(i/3) * (64 << 10)
						n = 64 << 10
					} else if mode == "whole" {
						off = 0
						n = int64(len(body))
					}
					done := s.beginOp()
					_, m, e := s.headServed("b", fmt.Sprint(i%3))
					if e != nil {
						done()
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, off, off+n)
					done()
					if e != nil || !bytes.Equal(got, body[off:off+n]) {
						t.Fatal("native remote exact", mode, i, e)
					}
				}
				t.Logf("dense=%t mode=%s reads=%d remote_gets=%d remote_payload_bytes=%d wall=%s", dense, mode, count, gets.Load()-g0, bytesRead.Load()-b0, time.Since(at))
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
