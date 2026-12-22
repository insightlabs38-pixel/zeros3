package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Experimental same-manifest whole reader only; not installed in HTTP or cache routing.
// The native source's own whole proof remains intact. Each consumer checks its own
// full digest and length, even after fallback. Source pieces are immutable private copies.
// The bound excludes each reader's returned slice and native source's existing buffer.
type flight78 struct {
	mu                 sync.Mutex
	factory            func() objectReader
	rd                 objectReader
	pieces             [][]byte
	first, next        int
	bytes, peak, limit int
	refs               int
	done               bool
	err                error
	produced, fallback int64
}
type flight78Reader struct {
	f         *flight78
	own       objectReader
	index     int
	off, size int64
	sum       hash.Hash
	want      [32]byte
	closed    bool
}

func newFlight78(open func() objectReader, limit int) *flight78 {
	return &flight78{factory: open, limit: limit}
}
func (f *flight78) add(size int64, want [32]byte) *flight78Reader {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refs++
	return &flight78Reader{f: f, size: size, want: want, sum: sha256.New()}
}
func (r *flight78Reader) detach() {
	f := r.f
	if f == nil {
		return
	}
	f.mu.Lock()
	f.refs--
	if f.refs == 0 {
		if f.rd != nil {
			f.rd.close()
			f.rd = nil
		}
		f.pieces = nil
		f.bytes = 0
	}
	f.mu.Unlock()
	r.f = nil
}
func (r *flight78Reader) close() {
	if r.closed {
		return
	}
	r.closed = true
	if r.own != nil {
		r.own.close()
		r.own = nil
	}
	r.detach()
}
func (r *flight78Reader) verified(data []byte, e error) ([]byte, error) {
	if e == io.EOF {
		if r.off != r.size || !bytes.Equal(r.sum.Sum(nil), r.want[:]) {
			return nil, errAuthMismatch
		}
		return nil, io.EOF
	}
	if e != nil {
		return nil, e
	}
	if int64(len(data)) > r.size-r.off {
		return nil, errAuthMismatch
	}
	r.sum.Write(data)
	r.off += int64(len(data))
	return data, nil
}
func (r *flight78Reader) fallback(f *flight78) ([]byte, error) {
	// Reopen the exact native whole reader; drain the omitted prefix through
	// its ordinary proof path. Never synthesize EOF from the shared ring.
	r.detach()
	r.own = f.factory()
	skip := r.off
	for skip > 0 {
		p, e := r.own.next()
		if e != nil {
			return nil, fmt.Errorf("native fallback prefix: %w", e)
		}
		n := min(skip, int64(len(p)))
		skip -= n
		if n < int64(len(p)) {
			return r.verified(p[n:], nil)
		}
	}
	return r.verified(r.own.next())
}
func (r *flight78Reader) next() ([]byte, error) {
	if r.closed {
		return nil, io.ErrClosedPipe
	}
	if r.own != nil {
		return r.verified(r.own.next())
	}
	f := r.f
	f.mu.Lock()
	if r.index < f.first {
		f.fallback++
		f.mu.Unlock()
		return r.fallback(f)
	}
	if r.index < f.next {
		p := bytes.Clone(f.pieces[r.index-f.first])
		r.index++
		f.mu.Unlock()
		return r.verified(p, nil)
	}
	if f.done {
		e := f.err
		f.mu.Unlock()
		return r.verified(nil, e)
	}
	if f.rd == nil {
		f.rd = f.factory()
	}
	p, e := f.rd.next()
	if e != nil {
		f.done, f.err = true, e
		f.rd.close()
		f.rd = nil
		f.mu.Unlock()
		return r.verified(nil, e)
	}
	// The requester gets its own piece, and a later follower gets a separate clone.
	f.produced += int64(len(p))
	f.next++
	r.index++
	if len(p) > f.limit {
		f.pieces = nil
		f.bytes = 0
		f.first = f.next
	} else {
		for (f.bytes+len(p) > f.limit || len(f.pieces) >= 256) && len(f.pieces) > 0 {
			f.bytes -= len(f.pieces[0])
			f.pieces[0] = nil
			f.pieces = f.pieces[1:]
			f.first++
		}
		f.pieces = append(f.pieces, bytes.Clone(p))
		f.bytes += len(p)
		f.peak = max(f.peak, f.bytes)
	}
	p = bytes.Clone(p)
	f.mu.Unlock()
	return r.verified(p, nil)
}

func flight78source(t *testing.T, path string) []byte {
	t.Helper()
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	w, e := gzip.NewWriterLevel(&b, gzip.BestCompression)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func flight78panel(t *testing.T, l *authLab, key string, want []byte) {
	t.Helper()
	entry, e := l.s.lookupObject("b", key)
	if e != nil {
		t.Fatal(e)
	}
	sm, e := l.s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	sha := sha256.Sum256(want)
	rec, e := l.s.authLoad(sha)
	if e != nil || rec == nil {
		t.Fatalf("native body unavailable: %v", e)
	}
	t.Logf("source=%s form=%d bytes=%d", key, rec.Form, len(want))
	// The reader that first drives production may close; a surviving follower
	// must still read exactly, whether the first piece is in the ring or not.
	{
		native := func() objectReader { return l.s.openBodyReaderFor(sm, byteRange{0, int64(len(want)) - 1}, false) }
		group := newFlight78(native, 128<<10)
		lead, follow := group.add(int64(len(want)), sha), group.add(int64(len(want)), sha)
		if _, e := lead.next(); e != nil {
			t.Fatal(e)
		}
		lead.close()
		got, e := df134All(follow)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("remaining reader", e)
		}
		if group.refs != 0 || group.bytes != 0 {
			t.Fatal("cancel did not release workspace")
		}
	}

	// Source uses the native body reader, not a synthetic predecoded byte slice.
	for _, clients := range []int{1, 2, 4} {
		for _, arm := range []string{"independent", "shared-fit", "shared-tight", "shared-tight-slow"} {
			if clients == 1 && arm == "shared-tight-slow" {
				continue
			}
			l.s.purgeServingCaches()
			var opens atomic.Int64
			open := func() objectReader {
				opens.Add(1)
				return l.s.openBodyReaderFor(sm, byteRange{0, int64(len(want)) - 1}, false)
			}
			limit := 512 << 10
			if arm == "shared-fit" {
				limit = 2 << 20
			}
			f := newFlight78(open, limit)
			readers := make([]objectReader, clients)
			for i := range readers {
				if arm != "independent" {
					readers[i] = f.add(int64(len(want)), sha)
				}
			}
			var wg sync.WaitGroup
			ready := make(chan struct{})
			errs := make(chan error, clients)
			var rt0, rt1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&rt0)
			start, cpu := time.Now(), fb13CPU()
			for i, r := range readers {
				wg.Go(func() {
					<-ready
					if r == nil {
						r = open()
					}
					defer r.close()
					if arm == "shared-tight-slow" && i == clients-1 {
						time.Sleep(15 * time.Millisecond)
					}
					sum := sha256.New()
					var size int
					for {
						p, e := r.next()
						if e == io.EOF {
							if size != len(want) || hex.EncodeToString(sum.Sum(nil)) != hex.EncodeToString(sha[:]) {
								errs <- fmt.Errorf("reader %d digest mismatch", i)
							}
							return
						}
						if e != nil {
							errs <- e
							return
						}
						sum.Write(p)
						size += len(p)
						if arm == "shared-tight-slow" && i == clients-1 {
							time.Sleep(time.Millisecond)
						}
					}
				})
			}
			close(ready)
			wg.Wait()
			wall, used := time.Since(start), fb13CPU()-cpu
			runtime.ReadMemStats(&rt1)
			close(errs)
			for e := range errs {
				t.Fatal(e)
			}
			if f.bytes != 0 || f.refs != 0 || f.peak > f.limit {
				t.Fatal("workspace ledger not closed")
			}
			t.Logf("clients=%d arm=%s opens=%d peak=%d fallback=%d shared_bytes=%d wall=%s cpu=%s alloc=%d", clients, arm, opens.Load(), f.peak, f.fallback, f.produced, wall, used, rt1.TotalAlloc-rt0.TotalAlloc)
		}
	}
}
func TestBacklogFlight78(t *testing.T) {
	root := os.Getenv("ZEROS3_FLIGHT78_ROOT")
	if root == "" {
		t.Fatal("actual source root required")
	}
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) < 2 {
		t.Fatal("real historical sources absent")
	}
	objs := []df0Object{{"version/00", flight78source(t, files[0])}, {"version/01", flight78source(t, files[1])}}
	l := df0Prepare(t, "archive", objs)
	if l == nil {
		t.Fatal("native archive setup unavailable")
	}
	l.open()
	flight78panel(t, l, objs[0].key, objs[0].raw)
	flight78panel(t, l, objs[1].key, objs[1].raw)
	l.verifyOK("native whole reader sharing prototype")
}
