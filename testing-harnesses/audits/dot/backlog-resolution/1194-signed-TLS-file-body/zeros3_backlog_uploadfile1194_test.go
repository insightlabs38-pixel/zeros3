package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func creds1194() Credentials {
	return Credentials{AccessKeyID: "LOCAL1194TESTACCESS", SecretAccessKey: "LocalOnlyTLSUpload1194DummySecret"}
}
func rusage1194() (cpu, rss int64) {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3, r.Maxrss * 1024
}
func TestBacklogUploadServer1194(t *testing.T) {
	dir := os.Getenv("ZEROS3_BACKLOG_1194_SERVER")
	if dir == "" {
		t.Skip("child only")
	}
	s, e := OpenStore(filepath.Join(dir, "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ts := httptest.NewTLSServer(NewServer(s, creds1194(), "us-east-1"))
	defer ts.Close()
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ts.Certificate().Raw})
	if e = os.WriteFile(filepath.Join(dir, "cert.pem"), cert, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "url"), []byte(ts.URL), 0600); e != nil {
		t.Fatal(e)
	}
	fmt.Println("READY1194")
	if _, e = io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native server deep", e, vr.Issues)
	}
}

type fileBody1194 struct {
	*os.File
	wg   *sync.WaitGroup
	once sync.Once
}

func (b *fileBody1194) Close() error {
	var e error
	b.once.Do(func() { e = b.File.Close(); b.wg.Done() })
	return e
}
func TestBacklogUploadClient1194(t *testing.T) {
	mode := os.Getenv("ZEROS3_BACKLOG_1194_CLIENT")
	if mode == "" {
		t.Skip("child only")
	}
	dir, source := os.Getenv("ZEROS3_BACKLOG_1194_CONTROL"), os.Getenv("ZEROS3_BACKLOG_1194_SOURCE")
	cert, e := os.ReadFile(filepath.Join(dir, "cert.pem"))
	if e != nil {
		t.Fatal(e)
	}
	url, e := os.ReadFile(filepath.Join(dir, "url"))
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(cert) {
		t.Fatal("local test cert")
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}}
	defer client.CloseIdleConnections()
	cfg := syncClientConfig{Endpoint: string(url), Creds: creds1194(), Region: "us-east-1", HTTPClient: client}
	f, e := os.Open(source)
	if e != nil {
		t.Fatal(e)
	}
	identity, e := f.Stat()
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	f.Close()
	if e != nil || n != identity.Size() {
		t.Fatal("source", e)
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	if digest != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("pinned source", digest)
	}
	// Establish same authenticated TLS connection before measurement.
	resp, warmBody, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b?list-type=2&max-keys=1", nil, nil)
	if e != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			t.Fatal("warm authenticated list", resp.StatusCode, string(warmBody), e)
		}
		t.Fatal("warm authenticated list", e)
	}
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	cpu0, rss0 := rusage1194()
	start := time.Now()
	ctx := context.Background()
	var wait func()
	if mode == "bytes" {
		b, e := os.ReadFile(source)
		if e != nil {
			t.Fatal(e)
		}
		// Same trusted exact payload digest already computed from immutable source; current native wrapper/ContentLength/retry ownership.
		resp, wait, e = cfg.signAndDoOnce(ctx, http.MethodPut, "/b/object", b, map[string]string{"Content-Type": "application/octet-stream"}, false, &digest)
		runtime.KeepAlive(b)
	} else {
		var wg sync.WaitGroup
		newBody := func() (io.ReadCloser, error) {
			f, e := os.Open(source)
			if e != nil {
				return nil, e
			}
			st, e := f.Stat()
			if e != nil || !os.SameFile(identity, st) || st.Size() != identity.Size() {
				f.Close()
				return nil, fmt.Errorf("owned immutable source identity changed")
			}
			wg.Add(1)
			return &fileBody1194{File: f, wg: &wg}, nil
		}
		body, be := newBody()
		if be != nil {
			t.Fatal(be)
		}
		req, be := http.NewRequestWithContext(ctx, http.MethodPut, string(url)+"/b/object", body)
		if be != nil {
			body.Close()
			t.Fatal(be)
		}
		req.ContentLength = identity.Size()
		req.GetBody = newBody
		req.Header.Set("Content-Type", "application/octet-stream")
		if be = signSigV4Request(req, creds1194(), "us-east-1", digest, time.Now()); be != nil {
			body.Close()
			t.Fatal(be)
		}
		resp, e = client.Do(req)
		wait = wg.Wait
	}
	if e != nil {
		if wait != nil {
			wait()
		}
		t.Fatal(e)
	}
	_, e = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	wait()
	if e != nil || resp.StatusCode != http.StatusOK {
		t.Fatal("actual signed PUT", e, resp.StatusCode)
	}
	elapsed := time.Since(start)
	cpu1, rss1 := rusage1194()
	runtime.ReadMemStats(&m1)
	// Independent exact native GET after timing.
	resp, e = cfg.signAndDoStream(context.Background(), http.MethodGet, "/b/object", nil, nil)
	if e != nil || resp.StatusCode != http.StatusOK {
		t.Fatal("native GET", e)
	}
	h.Reset()
	n, e = io.Copy(h, resp.Body)
	resp.Body.Close()
	if e != nil || n != identity.Size() || fmt.Sprintf("%x", h.Sum(nil)) != digest {
		t.Fatal("exact served original", n, e)
	}
	t.Logf("upload1194 mode=%s bytes=%d digest=%s alloc=%d cpu_ns=%d wall_ns=%d prior_peak=%d peak=%d", mode, identity.Size(), digest, m1.TotalAlloc-m0.TotalAlloc, cpu1-cpu0, elapsed.Nanoseconds(), rss0, rss1)
}
func TestBacklogUploadFile1194(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1194_ROOT")
	source := filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3")
	dir := t.TempDir()
	avail, total, e := statfsSpace(dir)
	if e != nil || avail < 2*spaceFloorAuto(total)+(80<<20) {
		t.Fatal("actual fixture space", avail, total, e)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogUploadServer1194$", "-test.v", "-test.timeout=4m")
	cmd.Env = append(os.Environ(), "ZEROS3_BACKLOG_1194_SERVER="+dir)
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	cmd.Stderr = cmd.Stdout
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	var logs bytes.Buffer
	ready := make(chan bool, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(out)
		seen := false
		for sc.Scan() {
			l := sc.Text()
			fmt.Fprintln(&logs, l)
			if l == "READY1194" && !seen {
				ready <- true
				seen = true
			}
		}
		if !seen {
			ready <- false
		}
	}()
	defer func() { in.Close(); <-done; _ = cmd.Wait() }()
	if !<-ready {
		t.Fatal("owned TLS server not ready")
	}
	for rot := 0; rot < 3; rot++ {
		for j := 0; j < 2; j++ {
			mode := "bytes"
			if (rot+j)%2 != 0 {
				mode = "file"
			}
			c := exec.Command(os.Args[0], "-test.run=^TestBacklogUploadClient1194$", "-test.v", "-test.timeout=90s")
			c.Env = append(os.Environ(), "ZEROS3_BACKLOG_1194_CLIENT="+mode, "ZEROS3_BACKLOG_1194_CONTROL="+dir, "ZEROS3_BACKLOG_1194_SOURCE="+source)
			b, e := c.CombinedOutput()
			t.Logf("child1194 rot=%d mode=%s\n%s", rot, mode, b)
			if e != nil || !strings.Contains(string(b), "upload1194 mode=") {
				t.Fatal("client", e)
			}
		}
	}
	in.Close()
	<-done
	if e = cmd.Wait(); e != nil {
		t.Fatal("server verification", e, logs.String())
	}
	t.Logf("actual server shutdown/deep verification\n%s", logs.String())
}
