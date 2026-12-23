package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type backlog187Counts struct{ gets, heads, read atomic.Int64 }

func (c *backlog187Counts) reset() { c.gets.Store(0); c.heads.Store(0); c.read.Store(0) }

type backlog187Writer struct {
	http.ResponseWriter
	n int64
}

func (w *backlog187Writer) Write(b []byte) (int, error) {
	n, e := w.ResponseWriter.Write(b)
	w.n += int64(n)
	return n, e
}
func (w *backlog187Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func backlog187Extent(h hash.Hash, x VolumeExtent) {
	var b [17]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(x.Off))
	binary.LittleEndian.PutUint64(b[8:16], uint64(x.Len))
	if x.Zero {
		b[16] = 1
	}
	h.Write(b[:])
}
func TestBacklogVolume187Remote(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const size = 64 << 20
	const payload = 8 << 20
	split := os.Getenv("ZEROS3_VOL187_SPLIT") == "1"
	target := int64(256 << 10)
	if os.Getenv("ZEROS3_VOL187_LARGE") == "1" {
		target = 16 << 20
	}
	for rep := range 2 {
		t.Run(fmt.Sprint(rep), func(t *testing.T) {
			backend, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer backend.Close()
			if e = backend.CreateBucket("remote-packs"); e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "LOCALVOL187TEST", SecretAccessKey: "OwnedLoopback187Fixture"}
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			handler := NewServer(backend, creds, "us-east-1")
			var c backlog187Counts
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				pack := strings.Contains(r.URL.Path, "/packs/") || strings.Contains(r.URL.Path, "/bundles/")
				if pack && r.Method == "GET" {
					c.gets.Add(1)
					time.Sleep(10 * time.Millisecond)
				}
				if pack && r.Method == "HEAD" {
					c.heads.Add(1)
				}
				cw := &backlog187Writer{ResponseWriter: w}
				handler.ServeHTTP(cw, r)
				if pack && r.Method == "GET" {
					c.read.Add(cw.n)
				}
			}))
			defer server.Close()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			v, e := s.VolumeCreate(size, VolumeGeometry{})
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if n, e := w.WriteAt(raw[:payload], 0); e != nil || n != payload {
				t.Fatal(n, e)
			}
			if e = w.WriteZeroes(32<<20, 4<<20); e != nil {
				t.Fatal(e)
			}
			v, e = w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if e = RemoteInit(dir, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "vol187", Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			if _, e = tierPolicySet(dir, tierPolicyRule{Scope: "current", Bucket: "~volumes", Tier: "cold"}); e != nil {
				t.Fatal(e)
			}
			if split {
				if _, e = tierPolicySet(dir, tierPolicyRule{Scope: "current", Bucket: "~volumes", Prefix: "map/", Tier: "hot"}); e != nil {
					t.Fatal(e)
				}
			}
			rep, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: target, Offload: true})
			if e != nil || !rep.LiveSetOK || rep.Offload == nil || rep.Offload.Packs == 0 {
				t.Fatal("rebalance/offload", e, rep.Offload)
			}
			t.Logf("split=%t target=%d offload_packs=%d objects=%d bundles=%d pack_bytes=%d verify_bytes=%d", split, target, rep.Offload.Packs, rep.Offload.Objects, rep.Offload.Bundles, rep.Offload.PackBytes, rep.Offload.VerifyBytes)
			c.reset()
			at := time.Now()
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			count := 0
			if e = rd.Extents(func(x VolumeExtent) error { backlog187Extent(h, x); count++; return nil }); e != nil {
				t.Fatal(e)
			}
			t.Logf("split=%t extent_count=%d extent_sha=%x map_gets=%d map_heads=%d map_network_bytes=%d map_wall=%s", split, count, h.Sum(nil), c.gets.Load(), c.heads.Load(), c.read.Load(), time.Since(at))
			if split && c.gets.Load() != 0 {
				t.Fatal("hot map required remote pack GET")
			}
			c.reset()
			got := make([]byte, payload)
			if n, e := rd.ReadAt(got, 0); e != nil || n != payload || !bytes.Equal(got, raw[:payload]) {
				t.Fatal("payload", n, e)
			}
			z := make([]byte, 4096)
			if n, e := rd.ReadAt(z, 32<<20); e != nil || n != len(z) || !bytes.Equal(z, make([]byte, len(z))) {
				t.Fatal("zero region", n, e)
			}
			t.Logf("split=%t data_gets=%d data_network_bytes=%d", split, c.gets.Load(), c.read.Load())
			rd.Close()
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
		})
	}
}
