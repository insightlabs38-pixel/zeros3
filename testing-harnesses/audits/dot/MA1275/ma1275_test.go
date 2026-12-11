package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma1275At struct {
	io.ReaderAt
	n atomic.Int64
}

func (a *ma1275At) ReadAt(b []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(b, off)
	a.n.Add(int64(n))
	return n, e
}

type ma1275Transport struct {
	base        http.RoundTripper
	calls, size atomic.Int64
}

func (tr *ma1275Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPut {
		tr.calls.Add(1)
		tr.size.Add(req.ContentLength)
	}
	return tr.base.RoundTrip(req)
}
func TestMA1275LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1275_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1275_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1275Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1275LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1275_CHILD=1")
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
			if u, ok := strings.CutPrefix(s.Text(), "MA1275_LOOPBACK "); ok {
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

func TestMA1275ClientAllocation(t *testing.T) {
	src, e := os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz")
	mustOK(t, e)
	for _, count := range []int{7, 40, 127} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			local, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer local.Close()
			builder, e := local.newPackBuilder(tierCold, nil, count)
			mustOK(t, e)
			block := make([]byte, 128<<10)
			for i := range count {
				off := i * 175733 % (len(src) - len(block))
				copy(block, src[off:])
				binary.LittleEndian.PutUint64(block, uint64(count*4096+i))
				builder.Add(sha256.Sum256(block), block)
			}
			path, records, e := builder.Finish()
			mustOK(t, e)
			sealed := filepath.Join(t.TempDir(), fmt.Sprintf("%x%s", builder.sum, packFileSuffix))
			mustOK(t, os.Rename(path, sealed))
			path = sealed
			_, parsed, e := loadPackFile(path)
			mustOK(t, e)
			if len(parsed) != len(records) || len(records) != count {
				t.Fatal("invalid native pack fixture")
			}
			f, e := os.Open(path)
			mustOK(t, e)
			defer f.Close()
			info, e := f.Stat()
			mustOK(t, e)
			n := info.Size()
			if n >= remotePartBytes || n < 512<<10 {
				t.Fatal("single upload range not covered", n)
			}
			key := fmt.Sprintf("packs/%x%s", builder.sum, packFileSuffix)
			truth := sha256.New()
			nn, e := io.Copy(truth, io.NewSectionReader(f, 0, n))
			mustOK(t, e)
			if nn != n {
				t.Fatal("pack proof incomplete")
			}
			native := truth.Sum(nil)
			backend := ma1275Origin(t)
			for pair := range 5 {
				for arm := range 3 {
					mode := (pair + arm) % 3
					t.Run(fmt.Sprintf("%d/%d", pair, mode), func(t *testing.T) {
						root := t.TempDir()
						df22Init(t, root, backend, fmt.Sprintf("ma1275-%d-%d", pair, mode))
						rs, e := remoteStoreFor(root)
						mustOK(t, e)
						defer closeRemoteStore(root)
						tr := &ma1275Transport{base: rs.http.Transport}
						if tr.base == nil {
							tr.base = http.DefaultTransport
						}
						orig := rs.http
						copyClient := *orig
						copyClient.Transport = tr
						copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
						rs.http = &copyClient
						defer func() { rs.http = orig }()
						ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
						defer cancel()
						source := &ma1275At{ReaderAt: f}
						var view ma1232View
						view.add(source, n)
						var a, z runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&a)
						start := time.Now()
						expectedReads := 2 * n
						h := sha256.New()
						nn, e := io.Copy(h, io.NewSectionReader(&view, 0, n))
						mustOK(t, e)
						if nn != n {
							t.Fatal("short hash pass")
						}
						want := h.Sum(nil)
						switch mode {
						case 0:
							mustOK(t, rs.upload(ctx, key, io.NewSectionReader(&view, 0, n), n))
						case 1:
							ma1275Bounce(t, ctx, rs, key, &view, n, hex.EncodeToString(want), false)
						case 2:
							ma1275Bounce(t, ctx, rs, key, &view, n, hex.EncodeToString(want), true)
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&z)
						got, e := rs.head(ctx, key)
						mustOK(t, e)
						if n != got {
							t.Fatal("signed HEAD differs", n, got)
						}
						out := sha256.New()
						mustOK(t, rs.stream(ctx, key, n, func() io.Writer { return out }))
						if !bytes.Equal(want, native) || !bytes.Equal(native, out.Sum(nil)) || tr.calls.Load() != 1 || tr.size.Load() != n || source.n.Load() != expectedReads {
							t.Fatal("transfer accounting or digest differs")
						}
						t.Logf("records=%d pair=%d mode=%d bytes=%d requests=1 source=%d alloc=%d wall_ns=%d sha=%x", count, pair, mode, n, source.n.Load(), z.TotalAlloc-a.TotalAlloc, wall.Nanoseconds(), want)
					})
				}
			}
		})
	}
}

func ma1275Bounce(t *testing.T, ctx context.Context, rs *remoteStore, key string, v *ma1232View, n int64, hash string, pipe bool) {
	target := rs.objectURL(key, "")
	end, e := url.Parse(target)
	mustOK(t, e)
	if end.Hostname() != "127.0.0.1" && end.Hostname() != "::1" {
		t.Fatal("no non-loopback endpoint")
	}
	var body ma1275Owned
	if pipe {
		body = ma1275Pipe(v, 0, n)
	} else {
		body = NewStream(v, 0, n)
	}
	stop := context.AfterFunc(ctx, func() { body.Close() })
	defer stop()
	wait := func() {
		body.Close()
		select {
		case <-body.Drained():
		case <-ctx.Done():
			t.Error("local source did not drain")
		}
	}
	defer wait()
	req, e := http.NewRequestWithContext(ctx, http.MethodPut, target, body)
	mustOK(t, e)
	req.ContentLength = n
	mustOK(t, signSigV4Request(req, rs.creds, rs.cfg.Region, hash, time.Now()))
	rsp, e := rs.http.Do(req)
	mustOK(t, e)
	defer rsp.Body.Close()
	if rsp.StatusCode != http.StatusOK || rsp.Header.Get("Etag") == "" {
		t.Fatal("signed bounce upload not accepted", rsp.StatusCode)
	}
	_, e = io.Copy(io.Discard, rsp.Body)
	mustOK(t, e)
}

type ma1275Owned interface {
	io.ReadCloser
	Drained() <-chan struct{}
}
type ma1275PipeBody struct {
	*io.PipeReader
	done chan struct{}
}

func (p *ma1275PipeBody) Drained() <-chan struct{} { return p.done }
func ma1275Pipe(src io.ReaderAt, off, n int64) *ma1275PipeBody {
	r, w := io.Pipe()
	body := &ma1275PipeBody{r, make(chan struct{})}
	go func() {
		defer close(body.done)
		scratch := make([]byte, ScratchBytes)
		_, e := io.CopyBuffer(w, io.NewSectionReader(src, off, n), scratch)
		w.CloseWithError(e)
	}()
	return body
}

type ma1275Blocked struct {
	started, released chan struct{}
	once              sync.Once
}

func (b *ma1275Blocked) ReadAt(p []byte, off int64) (int, error) {
	b.once.Do(func() { close(b.started) })
	<-b.released
	for i := range p {
		p[i] = byte(off + int64(i))
	}
	return len(p), nil
}
func TestMA1275PipeClosesCallerFirst(t *testing.T) {
	b := &ma1275Blocked{started: make(chan struct{}), released: make(chan struct{})}
	defer func() {
		select {
		case <-b.released:
		default:
			close(b.released)
		}
	}()
	x := ma1275Pipe(b, 0, 2*ScratchBytes)
	defer x.Close()
	done := make(chan struct{})
	var n int
	var e error
	go func() { n, e = x.Read(make([]byte, 7)); close(done) }()
	select {
	case <-b.started:
	case <-time.After(2 * time.Second):
		t.Fatal("test read not started")
	}
	x.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("close did not unblock caller")
	}
	if n != 0 || e != io.ErrClosedPipe {
		t.Fatal("caller result differs", n, e)
	}
	select {
	case <-x.Drained():
		t.Fatal("source released early")
	default:
	}
	close(b.released)
	select {
	case <-x.Drained():
	case <-time.After(2 * time.Second):
		t.Fatal("source was not drained")
	}
}
