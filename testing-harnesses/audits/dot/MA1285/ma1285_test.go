package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ma1285Source atomic.Int64
var ma1285Enabled atomic.Bool

type ma1285At struct{ io.ReaderAt }

func (a ma1285At) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(p, off)
	ma1285Source.Add(int64(n))
	return n, e
}
func TestMA1285LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1285_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1285_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1285Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1285LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1285_CHILD=1")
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
			if u, ok := strings.CutPrefix(s.Text(), "MA1285_LOOPBACK "); ok {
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

var ma1285Times [3]int64
var ma1285Start time.Time

type ma1285Delay struct{ base http.RoundTripper }

func (d ma1285Delay) RoundTrip(r *http.Request) (*http.Response, error) {
	tick := time.NewTimer(3 * time.Millisecond)
	defer tick.Stop()
	select {
	case <-tick.C:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return d.base.RoundTrip(r)
}

func TestMA1285SnapshotProofFullTiming(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, lane := range []struct {
		name    string
		n, size int
	}{
		{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20}, {"bundle", 2, 1250 << 10}, {"multi", 1, 19 << 20},
	} {
		t.Run(lane.name, func(t *testing.T) {
			backend := ma1285Origin(t)
			for pair := range 6 {
				for arm := range 2 {
					mode := (pair + arm) % 2
					t.Run(fmt.Sprintf("%d/%d", pair, mode), func(t *testing.T) {
						root := t.TempDir()
						s, e := OpenStore(root)
						mustOK(t, e)
						mustOK(t, s.CreateBucket("b"))
						var mirror []byte
						for i := range lane.n {
							d := genRandomBytes(int64(126150+i), lane.size)
							_, e = s.PutObject("b", fmt.Sprintf("root-%d", i), d, "application/octet-stream", nil)
							mustOK(t, e)
							s.sealSegments()
							if i == 0 {
								mirror = d
							}
						}
						mustOK(t, s.Close())
						_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
						mustOK(t, e)
						df22Init(t, root, backend, fmt.Sprintf("ma1285-%d-%d", pair, mode))
						s, e = OpenStore(root)
						mustOK(t, e)
						defer func() { s.Close(); closeRemoteStore(root) }()
						if lane.name == "single-wide-delayed" {
							rs, e := remoteStoreFor(root)
							mustOK(t, e)
							orig := rs.http
							base := orig.Transport
							if base == nil {
								base = http.DefaultTransport
							}
							copyClient := *orig
							copyClient.Transport = ma1285Delay{base}
							rs.http = &copyClient
							defer func() { rs.http = orig }()
						}
						opt := DefaultRemoteOffloadOptions()
						opt.Apply = true
						opt.BundleBelow = 0
						if lane.name == "bundle" {
							opt.BundleBelow = 4 << 20
							opt.ignoreCohorts = true
						}
						ma1285Enabled.Store(mode == 1)
						ma1285Source.Store(0)
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						ma1285Start = start
						ma1285Times = [3]int64{}
						q, e := s.remoteOffload(opt)
						mustOK(t, e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&y)
						source := ma1285Source.Load()
						expected := q.PackBytes * 2
						if strings.HasPrefix(lane.name, "single-") {
							expected = q.PackBytes
						}
						if q.Packs != lane.n || q.VerifyBytes != q.ObjectBytes || source != expected {
							t.Fatal("physical source proof mismatch", q, source, expected)
						}
						if (lane.name == "bundle") != (q.Bundles != 0) || (lane.name == "multi") != (q.Remote.Puts > int64(q.Objects)) {
							t.Fatal("transport control missing", q)
						}
						front, signer := newTestServerAndSignerFor(t, s)
						server := httptest.NewServer(front)
						defer server.Close()
						lo := 512
						res := doSignedRequest(t, server.Client(), server.URL, signer, "GET", "/b/root-0", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+4095)})
						got, e := io.ReadAll(res.Body)
						res.Body.Close()
						mustOK(t, e)
						if res.StatusCode != 206 || !bytes.Equal(got, mirror[lo:lo+4096]) {
							t.Fatal("signed output changed")
						}
						t.Logf("lane=%s pair=%d mode=%d source=%d reads=%d body=%d verified=%d puts=%d gets=%d alloc=%d elapsed=%d prep=%d send=%d verify=%d publish=%d",
							lane.name, pair, mode, q.PackBytes, source, q.ObjectBytes, q.VerifyBytes, q.Remote.Puts, q.Remote.Gets, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds(), ma1285Times[0], ma1285Times[1]-ma1285Times[0], ma1285Times[2]-ma1285Times[1], elapsed.Nanoseconds()-ma1285Times[2])
					})
				}
			}
		})
	}
}
