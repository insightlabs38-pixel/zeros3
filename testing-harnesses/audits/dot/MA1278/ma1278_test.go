package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1278LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1278_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1278_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1278Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1278LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1278_CHILD=1")
	command.Stderr = os.Stderr
	stdin, e := command.StdinPipe()
	mustOK(t, e)
	stdout, e := command.StdoutPipe()
	mustOK(t, e)
	mustOK(t, command.Start())
	ready := make(chan string, 1)
	reader := make(chan struct{})
	go func() {
		defer close(reader)
		defer close(ready)
		s := bufio.NewScanner(stdout)
		for s.Scan() {
			if u, ok := strings.CutPrefix(s.Text(), "MA1278_LOOPBACK "); ok {
				ready <- u
			}
		}
	}()
	t.Cleanup(func() {
		stdin.Close()
		<-reader
		if e := command.Wait(); e != nil {
			t.Error(e)
		}
		cancel()
	})
	var endpoint string
	select {
	case endpoint = <-ready:
	case <-time.After(12 * time.Second):
		t.Fatal("test origin start timed out")
	}
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Fatal("missing loopback setup", endpoint)
	}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF22REMOTEACCESS1")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF22RemoteSecretKeyForZeroS3Tests012345")
	return &df22Remote{url: endpoint, bucket: "remote-packs"}
}

var ma1278Scratch atomic.Int64

type ma1278Gate struct {
	base  http.RoundTripper
	seen  chan struct{}
	goNow chan struct{}
	calls atomic.Int64
}

func (g *ma1278Gate) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPut {
		g.calls.Add(1)
		select {
		case g.seen <- struct{}{}:
		case <-req.Context().Done():
			req.Body.Close()
			return nil, req.Context().Err()
		}
		select {
		case <-g.goNow:
		case <-req.Context().Done():
			req.Body.Close()
			return nil, req.Context().Err()
		}
	}
	return g.base.RoundTrip(req)
}
func ma1278Body(ctx context.Context, rs *remoteStore, k string, f *os.File, size int64, sha [32]byte) error {
	body := NewStream(f, 0, size)
	ma1278Scratch.Add(int64(len(body.buf)))
	defer ma1278Scratch.Add(-int64(len(body.buf)))
	defer func() { body.Close(); <-body.Drained() }()
	stop := context.AfterFunc(ctx, func() { body.Close() })
	defer stop()
	req, e := http.NewRequestWithContext(ctx, http.MethodPut, rs.objectURL(k, ""), body)
	if e != nil {
		return e
	}
	req.ContentLength = size
	if e = signSigV4Request(req, rs.creds, rs.cfg.Region, hex.EncodeToString(sha[:]), time.Now()); e != nil {
		return e
	}
	resp, e := rs.http.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Etag") == "" {
		return remoteStatusError(resp)
	}
	_, e = io.Copy(io.Discard, resp.Body)
	return e
}
func TestMA1278CalibratedHeldBodies(t *testing.T) {
	const n = 4
	const bodyBytes = 15 << 20
	type fixture struct {
		file *os.File
		sha  [32]byte
	}
	var files [n]fixture
	dir := t.TempDir()
	for i := range n {
		f, e := os.CreateTemp(dir, "body-")
		mustOK(t, e)
		defer f.Close()
		h := sha256.New()
		writer := io.MultiWriter(f, h)
		for j := range bodyBytes / (64 << 10) {
			b := genRandomBytes(int64(127200000+i*1000+j), 64<<10)
			_, e = writer.Write(b)
			mustOK(t, e)
		}
		files[i] = fixture{f, [32]byte(h.Sum(nil))}
	}
	origin := ma1278Origin(t)
	for pair := range 3 {
		for arm := range 2 {
			mode := (pair + arm) % 2
			t.Run(fmt.Sprintf("%d/%d", pair, mode), func(t *testing.T) {
				root := t.TempDir()
				df22Init(t, root, origin, fmt.Sprintf("ma1278-%d-%d", pair, mode))
				rs, e := remoteStoreFor(root)
				mustOK(t, e)
				defer closeRemoteStore(root)
				base := rs.http.Transport
				if base == nil {
					base = http.DefaultTransport
				}
				gate := &ma1278Gate{base: base, seen: make(chan struct{}, n), goNow: make(chan struct{})}
				orig := rs.http
				client := *orig
				client.Transport = gate
				client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
				rs.http = &client
				defer func() { rs.http = orig }()
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				runtime.GC()
				runtime.GC()
				var before, held, heldTwo runtime.MemStats
				runtime.ReadMemStats(&before)
				var wg sync.WaitGroup
				errs := make([]error, n)
				for i, f := range files {
					wg.Go(func() {
						key := fmt.Sprintf("remote-%d", i)
						if mode == 0 {
							errs[i] = rs.upload(ctx, key, io.NewSectionReader(f.file, 0, bodyBytes), bodyBytes)
						} else {
							errs[i] = ma1278Body(ctx, rs, key, f.file, bodyBytes, f.sha)
						}
					})
				}
				ready := true
				for range n {
					select {
					case <-gate.seen:
					case <-ctx.Done():
						ready = false
					}
				}
				runtime.GC()
				runtime.ReadMemStats(&held)
				runtime.GC()
				runtime.ReadMemStats(&heldTwo)
				scratch := ma1278Scratch.Load()
				wantScratch := int64(0)
				if mode == 1 {
					wantScratch = n * ScratchBytes
				}
				close(gate.goNow)
				wg.Wait()
				if scratch != wantScratch || ma1278Scratch.Load() != 0 {
					t.Fatal("scratch ownership or accounting crossed", scratch, wantScratch)
				}
				if !ready || gate.calls.Load() != n {
					t.Fatal("held body control missing", gate.calls.Load())
				}
				for i, f := range files {
					mustOK(t, errs[i])
					key := fmt.Sprintf("remote-%d", i)
					size, e := rs.head(ctx, key)
					mustOK(t, e)
					if size != bodyBytes {
						t.Fatal("HEAD size mismatch", size)
					}
					h := sha256.New()
					mustOK(t, rs.stream(ctx, key, size, func() io.Writer { return h }))
					if [32]byte(h.Sum(nil)) != f.sha {
						t.Fatal("full signed proof differed", i)
					}
				}
				t.Logf("pair=%d mode=%d concurrent=%d declared=%d heap_base=%d heap_first=%d heap_second=%d delta_first=%d delta_second=%d exact_scratch=%d", pair, mode, n, n*bodyBytes, before.HeapAlloc, held.HeapAlloc, heldTwo.HeapAlloc, int64(held.HeapAlloc)-int64(before.HeapAlloc), int64(heldTwo.HeapAlloc)-int64(before.HeapAlloc), scratch)
			})
		}
	}
}
