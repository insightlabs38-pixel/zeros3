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
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ma1288Source atomic.Int64
var ma1288Enabled atomic.Bool

type ma1288At struct{ io.ReaderAt }

func (a ma1288At) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(p, off)
	ma1288Source.Add(int64(n))
	return n, e
}
func TestMA1288LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1288_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1288_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1288Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1288LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1288_CHILD=1")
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
			if u, ok := strings.CutPrefix(s.Text(), "MA1288_LOOPBACK "); ok {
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

var ma1288Times [3]int64
var ma1288Start time.Time
var ma1288Mode int
var ma1288IndexNS, ma1288WaitNS int64
var ma1288IndexFile atomic.Int64

type ma1288IndexAt struct{ io.ReaderAt }

func (a ma1288IndexAt) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(p, off)
	ma1288IndexFile.Add(int64(n))
	return n, e
}

type ma1288Delay struct{ base http.RoundTripper }

func (d ma1288Delay) RoundTrip(r *http.Request) (*http.Response, error) {
	tick := time.NewTimer(3 * time.Millisecond)
	defer tick.Stop()
	select {
	case <-tick.C:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return d.base.RoundTrip(r)
}

type ma1288CooperativeAt struct {
	base  io.ReaderAt
	since int
}

func (a *ma1288CooperativeAt) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.base.ReadAt(p, off)
	a.since += n
	if a.since >= 256<<10 {
		a.since = 0
		runtime.Gosched()
	}
	return n, e
}

type ma1288PeerResult struct {
	service, scheduled []int64
	err                error
}

func ma1288Peer(ctx context.Context, client *http.Client, url string, creds Credentials, want []byte, begin time.Time, count int) ma1288PeerResult {
	result := ma1288PeerResult{}
	for i := range count {
		scheduled := begin.Add(time.Duration(i) * time.Millisecond)
		if wait := time.Until(scheduled); wait > 0 {
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				result.err = ctx.Err()
				return result
			}
		}
		now := time.Now()
		r, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if e != nil {
			result.err = e
			return result
		}
		r.Header.Set("Range", "bytes=512-4607")
		if e = signSigV4Request(r, creds, "us-east-1", emptySHA256Hex, now); e != nil {
			result.err = e
			return result
		}
		resp, e := client.Do(r)
		if e != nil {
			result.err = e
			return result
		}
		data, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil || resp.StatusCode != 206 || !bytes.Equal(data, want) {
			result.err = fmt.Errorf("foreground result status=%d len=%d err=%v", resp.StatusCode, len(data), e)
			return result
		}
		result.service = append(result.service, time.Since(now).Nanoseconds())
		result.scheduled = append(result.scheduled, time.Since(scheduled).Nanoseconds())
	}
	return result
}
func ma1288Pct(data []int64, p int) int64 {
	clone := slices.Clone(data)
	slices.Sort(clone)
	return clone[(len(clone)*p+99)/100-1]
}

func TestMA1288CooperativeForeground(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, lane := range []struct {
		name    string
		n, size int
	}{
		{"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20},
	} {
		t.Run(lane.name, func(t *testing.T) {
			backend := ma1288Origin(t)
			peer, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer peer.Close()
			mustOK(t, peer.CreateBucket("foreground"))
			mirror := b5Text(128300, 256<<10)
			_, e = peer.PutObject("foreground", "object", mirror, "application/octet-stream", nil)
			mustOK(t, e)
			creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
			front := httptest.NewServer(NewServer(peer, creds, "us-east-1"))
			defer front.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			target := front.URL + "/foreground/object"
			want := mirror[512:4608]
			warm := ma1288Peer(ctx, front.Client(), target, creds, want, time.Now(), 8)
			mustOK(t, warm.err)

			for pair := range 6 {
				for arm := range 3 {
					mode := 1 + (pair+arm)%3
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
						df22Init(t, root, backend, fmt.Sprintf("ma1288-%d-%d", pair, mode))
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
							copyClient.Transport = ma1288Delay{base}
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
						ma1288Enabled.Store(true)
						ma1288Mode = mode
						ma1288IndexNS = 0
						ma1288WaitNS = 0
						ma1288IndexFile.Store(0)
						ma1288Source.Store(0)
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						ma1288Start = start
						ma1288Times = [3]int64{}
						done := make(chan ma1288PeerResult, 1)
						go func() { done <- ma1288Peer(ctx, front.Client(), target, creds, want, start, 200) }()
						q, e := s.remoteOffload(opt)
						mustOK(t, e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&y)
						peerTimes := <-done
						mustOK(t, peerTimes.err)
						if len(peerTimes.service) != 200 {
							t.Fatal("missing foreground requests", len(peerTimes.service))
						}
						t.Logf("foreground lane=%s pair=%d mode=%d count=%d service50=%d service95=%d scheduled95=%d service_ns=%v scheduled_ns=%v",
							lane.name, pair, mode, len(peerTimes.service), ma1288Pct(peerTimes.service, 50),
							ma1288Pct(peerTimes.service, 95), ma1288Pct(peerTimes.scheduled, 95), peerTimes.service, peerTimes.scheduled)

						source := ma1288Source.Load()
						expected := q.PackBytes
						if q.Packs != 1 || q.Bundles != 0 || q.Objects != 1 || q.Remote.Puts != 1 || q.VerifyBytes != q.ObjectBytes || source != expected {
							t.Fatal("single pack/source proof mismatch", q, source, expected)
						}
						indexFile := ma1288IndexFile.Load()
						if (indexFile > 0) != (mode == 0) || ma1288IndexNS <= 0 {
							t.Fatal("index phase mismatch", mode, indexFile, ma1288IndexNS)
						}
						for _, pack := range s.packSnap().packs {
							if pack.tier == tierCold {
								side, e := readRemoteSidecar(remoteSidecarPath(pack.path))
								mustOK(t, e)
								if side.ReadIndexBytes <= 0 || side.ReadIndexSHA256 == "" {
									t.Fatal("missing verified sidecar")
								}
							}
						}
						offloadFront, signer := newTestServerAndSignerFor(t, s)
						server := httptest.NewServer(offloadFront)
						defer server.Close()
						lo := 512
						res := doSignedRequest(t, server.Client(), server.URL, signer, "GET", "/b/root-0", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+4095)})
						got, e := io.ReadAll(res.Body)
						res.Body.Close()
						mustOK(t, e)
						if res.StatusCode != 206 || !bytes.Equal(got, mirror[lo:lo+4096]) {
							t.Fatal("signed output changed")
						}
						t.Logf("lane=%s pair=%d mode=%d source=%d reads=%d body=%d verified=%d puts=%d gets=%d alloc=%d elapsed=%d prep=%d send=%d verify=%d publish=%d index=%d index_wait=%d index_file=%d gc=%d gc_pause=%d",
							lane.name, pair, mode, q.PackBytes, source, q.ObjectBytes, q.VerifyBytes, q.Remote.Puts, q.Remote.Gets, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds(), ma1288Times[0], ma1288Times[1]-ma1288Times[0], ma1288Times[2]-ma1288Times[1], elapsed.Nanoseconds()-ma1288Times[2], ma1288IndexNS, ma1288WaitNS, indexFile, y.NumGC-x.NumGC, y.PauseTotalNs-x.PauseTotalNs)
					})
				}
			}
		})
	}
}
