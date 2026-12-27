package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

type gate2049 struct {
	entered, release, done chan struct{}
	claimed                atomic.Bool
	written                atomic.Int64
	cancelled              atomic.Bool
	cut                    int64
}
type writer2049 struct {
	http.ResponseWriter
	req     *http.Request
	g       *gate2049
	entered bool
}

func (w *writer2049) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		n := min(len(p), 16<<10)
		k, e := w.ResponseWriter.Write(p[:n])
		total += k
		w.g.written.Add(int64(k))
		if f, ok := w.ResponseWriter.(http.Flusher); ok {
			f.Flush()
		}
		if e != nil {
			return total, e
		}
		if k == 0 {
			return total, io.ErrShortWrite
		}
		p = p[k:]
		if !w.entered && w.g.written.Load() >= w.g.cut {
			w.entered = true
			close(w.g.entered)
			select {
			case <-w.req.Context().Done():
				w.g.cancelled.Store(true)
				return total, w.req.Context().Err()
			case <-w.g.release:
			}
		}
	}
	return total, nil
}
func (w *writer2049) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *writer2049) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func TestBacklogActualRemoteCancellation2049(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	origin, e := OpenStore(t.TempDir())
	must(e)
	defer origin.Close()
	must(origin.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2049", SecretAccessKey: "OwnedCancellationReference"}
	h := NewServer(origin, cred, "us-east-1")
	var gate atomic.Pointer[gate2049]
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g := gate.Load()
		if g != nil && r.Method == "GET" && r.Header.Get("Range") != "" && g.claimed.CompareAndSwap(false, true) {
			defer close(g.done)
			h.ServeHTTP(&writer2049{ResponseWriter: w, req: r, g: g}, r)
			if r.Context().Err() != nil {
				g.cancelled.Store(true)
			}
			return
		}
		h.ServeHTTP(w, r)
	}))
	defer server.Close()
	oldDisk, oldCache, oldHedge, oldAhead := remoteDiskCacheBytes, remoteCacheBytes, remoteHedge, remoteReadahead
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 8 << 20
	remoteHedge = false
	remoteReadahead = false
	defer func() {
		remoteDiskCacheBytes = oldDisk
		remoteCacheBytes = oldCache
		remoteHedge = oldHedge
		remoteReadahead = oldAhead
	}()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	raw, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	p, e := s.newPackBuilder(tierCold, nil, 16)
	must(e)
	var ids [][32]byte
	for i := 0; i < 16; i++ {
		b := raw[i*65536 : (i+1)*65536]
		id := sha256.Sum256(b)
		p.Add(id, b)
		ids = append(ids, id)
	}
	path, entries, e := p.Finish()
	must(e)
	physical, e := os.ReadFile(path)
	must(e)
	_, e = s.publishPack(tierCold, path, entries)
	must(e)
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "cancel2049", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	rep, e := s.remoteOffload(opt)
	must(e)
	if rep.Packs != 1 || !s.hasRemoteBodies() {
		t.Fatal("actual physical offload", rep)
	}
	must(s.Close())
	for _, q := range []struct {
		name         string
		drop, waiter bool
		length       int64
	}{{"baseline", false, false, 768 << 10}, {"unused-large", true, false, 768 << 10}, {"waiting-large", true, true, 768 << 10}, {"unused-small", true, false, 128 << 10}} {
		t.Run(q.name, func(t *testing.T) {
			s, e := OpenStore(root)
			must(e)
			defer s.Close()
			st := s.packSnap()
			loc, ok := st.lookup(ids[0])
			if !ok {
				t.Fatal("native root locator")
			}
			body := remoteBodyAt(st.packs[loc.pack].path)
			if body == nil {
				t.Fatal("native registered offload")
			}
			rs, e := remoteStoreFor(root)
			must(e)
			rs.noteObject(body.side)
			before := rs.snapshot()
			start := body.side.Offset
			n := q.length
			g := &gate2049{entered: make(chan struct{}), release: make(chan struct{}), done: make(chan struct{}), cut: 32 << 10}
			gate.Store(g)
			defer gate.Store(nil)
			var group *remoteGroup
			if q.drop {
				group = &remoteGroup{}
			}
			rs.prefetchAs(body.side.Key, body.side.ObjectSize, [][2]int64{{start, start + n}}, true, group)
			select {
			case <-g.entered:
			case <-time.After(5 * time.Second):
				close(g.release)
				t.Fatal("actual signed prefetch did not reach gate")
			}
			var done chan error
			var demand []byte
			if q.waiter {
				off := start + n - remotePageBytes
				demand = make([]byte, 4096)
				done = make(chan error, 1)
				go func() { done <- rs.readAt(body.side.Key, body.side.ObjectSize, demand, off, true) }()
				deadline := time.Now().Add(2 * time.Second)
				waiting := false
				for time.Now().Before(deadline) {
					rs.mu.Lock()
					pg := rs.pages[remotePageKey{body.side.Key, off / remotePageBytes}]
					rs.mu.Unlock()
					if pg != nil && pg.waiting.Load() > 0 {
						waiting = true
						break
					}
					time.Sleep(time.Millisecond)
				}
				if !waiting {
					close(g.release)
					t.Fatal("actual demand waiter not observed")
				}
			}
			if q.drop {
				group.drop()
			}
			if q.name == "unused-large" {
				select {
				case <-g.done:
				case <-time.After(2 * time.Second):
					close(g.release)
					t.Fatal("unused large actual fill not cancelled")
				}
				close(g.release)
				if !g.cancelled.Load() {
					t.Fatal("actual HTTP cancellation not observed")
				}
			} else {
				close(g.release)
				select {
				case <-g.done:
				case <-time.After(5 * time.Second):
					t.Fatal("control actual fill incomplete")
				}
				if g.cancelled.Load() {
					t.Fatal("control incorrectly cancelled")
				}
			}
			if q.waiter {
				select {
				case e := <-done:
					must(e)
				case <-time.After(5 * time.Second):
					t.Fatal("waiting demand not completed")
				}
				off := n - remotePageBytes
				if !bytes.Equal(demand, physical[off:off+4096]) {
					t.Fatal("exact demand after drop")
				}
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			t.Logf("actual case=%s planned=%d server-written=%d cancelled=%t GETs=%d get-bytes=%d", q.name, n, g.written.Load(), g.cancelled.Load(), d.Gets, d.GetBytes)
			if q.name == "unused-large" && g.written.Load() > 64<<10 {
				t.Fatal("controlled server wrote too far after cancellation")
			}
			gate.Store(nil)
			exact := make([]byte, 4096)
			must(rs.readAt(body.side.Key, body.side.ObjectSize, exact, start+n-remotePageBytes, true))
			if !bytes.Equal(exact, physical[n-remotePageBytes:n-remotePageBytes+4096]) {
				t.Fatal("exact fallback read")
			}
		})
	}
	fmt.Println("actual owned local signed cancellation control complete")
}
