package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

type ma2575Gate struct {
	next     http.RoundTripper
	once     atomic.Bool
	entered  chan struct{}
	release  chan struct{}
	canceled atomic.Bool
}

func (g *ma2575Gate) CloseIdleConnections() {
	if closer, ok := g.next.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}
func (g *ma2575Gate) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == "GET" && r.Header.Get("Range") != "" && g.once.CompareAndSwap(false, true) {
		close(g.entered)
		select {
		case <-r.Context().Done():
			g.canceled.Store(true)
			return nil, r.Context().Err()
		case <-g.release:
		}
	}
	return g.next.RoundTrip(r)
}
func TestMA2575SharedReaderWhileClosingOtherHandle(t *testing.T) {
	oldGrace, oldDisk, oldAhead := remoteCloseGrace, remoteDiskCacheBytes, remoteReadahead
	remoteCloseGrace, remoteDiskCacheBytes, remoteReadahead = 40*time.Millisecond, 0, false
	t.Cleanup(func() { remoteCloseGrace, remoteDiskCacheBytes, remoteReadahead = oldGrace, oldDisk, oldAhead })
	writer, root, bodies, _, first := df55Offloaded(t, 4, 1300000)
	reader, e := OpenStoreShared(root)
	mustOK(t, e)
	defer reader.Close()
	rs, e := remoteStoreFor(reader.root)
	mustOK(t, e)
	if rs != first {
		t.Fatal("two same-process handles did not share the tested client")
	}
	var b *remoteBody
	for _, p := range reader.packSnap().packs {
		if x := remoteBodyAt(p.path); x != nil && x.side.ObjectSize >= 3*remotePageBytes {
			b = x
			break
		}
	}
	if b == nil {
		t.Fatal("no remote pack read to test")
	}
	name, size := b.side.Key, b.side.ObjectSize
	want := make([]byte, remotePageBytes)
	mustOK(t, rs.readAt(name, size, want, 0, false))
	rs.invalidate(name, 0, remotePageBytes)
	next := rs.http.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	g := &ma2575Gate{next: next, entered: make(chan struct{}), release: make(chan struct{})}
	rs.http.Transport = g
	received := make([]byte, len(want))
	done := make(chan error, 1)
	go func() { done <- rs.readAtCtx(context.Background(), name, size, received, 0, true) }()
	select {
	case <-g.entered:
	case <-time.After(3 * time.Second):
		close(g.release)
		t.Fatal("signed read did not reach gate")
	}
	closed := make(chan error, 1)
	go func() { closed <- writer.Close() }()
	select {
	case e = <-closed:
		mustOK(t, e)
	case <-time.After(3 * time.Second):
		close(g.release)
		t.Fatal("other handle did not close")
	}
	close(g.release)
	select {
	case e = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("read did not settle")
	}
	canceled := g.canceled.Load()
	if canceled || e != nil || !bytes.Equal(received, want) {
		t.Fatalf("did not preserve another handle's read: canceled=%v err=%v", canceled, e)
	}
	if e == nil && !bytes.Equal(received, want) {
		t.Fatal("successful remote response returned wrong bytes")
	}
	fresh, err := remoteStoreFor(reader.root)
	mustOK(t, err)
	if fresh != rs {
		t.Fatal("nonfinal close should not replace the shared client")
	}
	for k, want := range bodies {
		_, got, err := reader.GetObject("b", k)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatal("subsequent reader returned wrong bytes")
		}
	}
	mustOK(t, reader.Close())
	replacement, err := remoteStoreFor(root)
	mustOK(t, err)
	defer closeRemoteStore(root)
	if replacement == rs {
		t.Fatal("final close should replace the shared client")
	}
	t.Logf("MA2575 arm=%s gated_request_canceled=%v initial_success=%v error=%s subsequent_exact=true", os.Getenv("MA2575_ARM"), canceled, e == nil, fmt.Sprint(e))
}
