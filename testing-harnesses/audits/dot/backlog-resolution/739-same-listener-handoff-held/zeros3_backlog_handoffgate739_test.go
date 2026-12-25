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
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Test-only quiescent serving gate. It never changes a live Server's store
// pointer. Requests admitted before freezing drain; requests arriving during
// the transition wait on a bounded caller context. A failed replacement never
// reuses a closed handler.
type gate739 struct {
	mu             sync.Mutex
	handler        http.Handler
	pending        int
	freezing       bool
	ready, drained chan struct{}
	freezeStarted  chan struct{}
	waitNotice     chan struct{}
	holdKey        string
	held, release  chan struct{}
	holdOnce       sync.Once
}

func (g *gate739) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for {
		g.mu.Lock()
		if g.freezing {
			ready := g.ready
			g.mu.Unlock()
			if g.waitNotice != nil {
				select {
				case g.waitNotice <- struct{}{}:
				default:
				}
			}
			select {
			case <-ready:
				continue
			case <-r.Context().Done():
				return
			}
		}
		h := g.handler
		if h == nil {
			g.mu.Unlock()
			http.Error(w, "store not available", 503)
			return
		}
		g.pending++
		g.mu.Unlock()
		defer func() {
			g.mu.Lock()
			g.pending--
			if g.freezing && g.pending == 0 {
				close(g.drained)
			}
			g.mu.Unlock()
		}()
		if r.URL.Path == g.holdKey {
			g.holdOnce.Do(func() { close(g.held); <-g.release })
		}
		h.ServeHTTP(w, r)
		return
	}
}
func (g *gate739) freeze(ctx context.Context, replace func() (http.Handler, error)) error {
	g.mu.Lock()
	if g.freezing {
		g.mu.Unlock()
		return fmt.Errorf("already freezing")
	}
	g.freezing = true
	g.ready = make(chan struct{})
	g.drained = make(chan struct{})
	if g.pending == 0 {
		close(g.drained)
	}
	if g.freezeStarted != nil {
		close(g.freezeStarted)
	}
	drained := g.drained
	g.mu.Unlock()
	select {
	case <-ctx.Done():
		g.mu.Lock()
		g.freezing = false
		close(g.ready)
		g.mu.Unlock()
		return ctx.Err()
	case <-drained:
	}
	next, e := replace()
	g.mu.Lock()
	g.handler = next
	g.freezing = false
	close(g.ready)
	g.mu.Unlock()
	return e
}
func gate739Request(ctx context.Context, url, method string, b []byte, c Credentials) (int, []byte, error) {
	r, e := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(b))
	if e != nil {
		return 0, nil, e
	}
	if e = signSigV4Request(r, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(b)), time.Now()); e != nil {
		return 0, nil, e
	}
	res, e := http.DefaultClient.Do(r)
	if e != nil {
		return 0, nil, e
	}
	defer res.Body.Close()
	data, e := io.ReadAll(res.Body)
	return res.StatusCode, data, e
}
func TestBacklogNativeHandoffGate739(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_739_ROOT")
	creds := Credentials{AccessKeyID: "LOCALHANDOFF739", SecretAccessKey: "test-only-739"}
	for _, fam := range []string{"A", "B"} {
		for _, count := range []int{128, 1024} {
			t.Run(fmt.Sprintf("%s/%d", fam, count), func(t *testing.T) {
				raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "src", "new.go"))
				if e != nil {
					t.Fatal(e)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("src"); e != nil {
					t.Fatal(e)
				}
				expected := map[string][]byte{}
				for i := range count {
					n := 1024 + i%5*321
					off := i * 3919 % (len(raw) - n)
					b := raw[off : off+n]
					key := fmt.Sprintf("file-%04d", i)
					expected[key] = b
					release := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(n), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("src", key, ing, "application/octet-stream", nil, putCondition{})
					}
					release()
					if e != nil {
						t.Fatal(e)
					}
				}
				g := &gate739{handler: NewServer(s, creds, "us-east-1"), freezeStarted: make(chan struct{}), waitNotice: make(chan struct{}, 3), holdKey: "/src/last-write", held: make(chan struct{}), release: make(chan struct{})}
				ts := httptest.NewServer(g)
				defer ts.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				last := []byte("actual last accepted write")
				type response struct {
					code    int
					data    []byte
					e       error
					elapsed time.Duration
				}
				putDone := make(chan response, 1)
				go func() {
					at := time.Now()
					code, b, e := gate739Request(ctx, ts.URL+"/src/last-write", http.MethodPut, last, creds)
					putDone <- response{code, b, e, time.Since(at)}
				}()
				select {
				case <-g.held:
				case <-ctx.Done():
					t.Fatal("write not admitted")
				}
				var rd *Store
				sealDone := make(chan error, 1)
				var transition time.Duration
				go func() {
					at := time.Now()
					err := g.freeze(ctx, func() (http.Handler, error) {
						if e := s.Close(); e != nil {
							return nil, e
						}
						rep, e := HandoffSeal(dir)
						if e != nil || rep.State != handoffSealed {
							return nil, fmt.Errorf("native seal %v %v", rep, e)
						}
						rd, e = OpenStoreShared(dir)
						if e != nil {
							return nil, e
						}
						return NewServer(rd, creds, "us-east-1"), nil
					})
					transition = time.Since(at)
					sealDone <- err
				}()
				select {
				case <-g.freezeStarted:
				case <-ctx.Done():
					close(g.release)
					t.Fatal("gate did not freeze")
				}
				queued := make(chan response, 3)
				for _, path := range []string{"file-0000", fmt.Sprintf("file-%04d", count-1), "last-write"} {
					go func(k string) {
						at := time.Now()
						code, b, e := gate739Request(ctx, ts.URL+"/src/"+k, http.MethodGet, nil, creds)
						queued <- response{code, b, e, time.Since(at)}
					}(path)
				}
				for range 3 {
					select {
					case <-g.waitNotice:
					case <-ctx.Done():
						close(g.release)
						t.Fatal("queued request did not reach gate")
					}
				}
				// Exactly queued cancellation without reaching either store.
				dead, cancelDead := context.WithCancel(ctx)
				cancelDead()
				if _, _, e = gate739Request(dead, ts.URL+"/src/file-0000", http.MethodGet, nil, creds); e == nil {
					close(g.release)
					t.Fatal("canceled request unexpectedly completed")
				}
				close(g.release)
				p := <-putDone
				if p.e != nil || p.code != 200 {
					t.Fatal("admitted write", p)
				}
				if e = <-sealDone; e != nil {
					t.Fatal(e)
				}
				defer func() {
					if rd != nil {
						rd.Close()
					}
				}()
				targets := map[[32]byte]bool{sha256.Sum256(expected["file-0000"]): true, sha256.Sum256(expected[fmt.Sprintf("file-%04d", count-1)]): true, sha256.Sum256(last): true}
				var worst time.Duration
				for range 3 {
					r := <-queued
					if r.e != nil || r.code != 200 || !targets[sha256.Sum256(r.data)] {
						t.Fatal("queued exact read", r.code, r.e)
					}
					delete(targets, sha256.Sum256(r.data))
					worst = max(worst, r.elapsed)
				}
				if len(targets) != 0 {
					t.Fatal("not every queued body")
				}
				if code, _, e := gate739Request(ctx, ts.URL+"/src/after-seal", http.MethodPut, []byte("must not publish"), creds); e != nil || code != 403 {
					t.Fatal("native sealed refusal", code, e)
				}
				if code, _, e := gate739Request(ctx, ts.URL+"/src/after-seal", http.MethodGet, nil, creds); e != nil || code != 404 {
					t.Fatal("refused write visible", code, e)
				}
				if v, e := rd.Verify(true); e != nil || !v.OK() {
					t.Fatal(v, e)
				}
				t.Logf("handoff739 family=%s count=%d transition=%s max_queued=%s accepted_write=%s same_listener=true", fam, count, transition, worst, p.elapsed)
				// The server gate remains sealed and the local native owner can cancel only
				// the uncommitted handoff once the reader is closed.
				if e = rd.Close(); e != nil {
					t.Fatal(e)
				}
				rd = nil
				if _, e = HandoffCancel(dir, false); e != nil {
					t.Fatal(e)
				}
				final, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer final.Close()
				_, sm, e := final.headServed("src", "last-write")
				if e != nil {
					t.Fatal(e)
				}
				b, e := final.readServedRange(sm, 0, int64(len(last)))
				if e != nil || !bytes.Equal(b, last) {
					t.Fatal("post cancel exact", b, e)
				}
			})
		}
	}
}
