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
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

var ma1292Source atomic.Int64
var ma1292Enabled atomic.Bool

type ma1292At struct{ io.ReaderAt }

func (a ma1292At) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(p, off)
	ma1292Source.Add(int64(n))
	return n, e
}
func TestMA1292LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1292_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1292_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1292Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1292LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1292_CHILD=1")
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
			if u, ok := strings.CutPrefix(s.Text(), "MA1292_LOOPBACK "); ok {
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

var ma1292Times [3]int64
var ma1292Start time.Time

type ma1292Delay struct{ base http.RoundTripper }

func (d ma1292Delay) RoundTrip(r *http.Request) (*http.Response, error) {
	tick := time.NewTimer(3 * time.Millisecond)
	defer tick.Stop()
	select {
	case <-tick.C:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return d.base.RoundTrip(r)
}

func ma1292Must(e error) {
	if e != nil {
		panic(e)
	}
}
func ma1292Discard(f *os.File, n int) {
	const adviseDontNeed = 4
	_, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, adviseDontNeed, 0, 0)
	runtime.KeepAlive(f)
	if e != 0 {
		panic(e)
	}
}
func ma1292Resident(f *os.File, n int) int {
	data, e := syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_SHARED)
	ma1292Must(e)
	defer syscall.Munmap(data)
	v := make([]byte, (n+os.Getpagesize()-1)/os.Getpagesize())
	_, _, eno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&data[0])), uintptr(n), uintptr(unsafe.Pointer(&v[0])))
	if eno != 0 {
		panic(eno)
	}
	pages := 0
	for _, b := range v {
		pages += int(b & 1)
	}
	runtime.KeepAlive(data)
	runtime.KeepAlive(v)
	runtime.KeepAlive(f)
	return pages
}
func ma1292ReadBytes() int64 {
	b, e := os.ReadFile("/proc/self/io")
	ma1292Must(e)
	for _, line := range strings.Split(string(b), "\n") {
		if value, ok := strings.CutPrefix(line, "read_bytes:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			ma1292Must(e)
			return n
		}
	}
	panic("process storage accounting unavailable")
}

var ma1292FD *os.File
var ma1292Size, ma1292Initial int
var ma1292Evict bool
var ma1292IO [5]int64
var ma1292BeforeUpload, ma1292AfterEviction int

func ma1292Mark(phase int) {
	ma1292IO[phase+1] = ma1292ReadBytes()
	if phase == 0 {
		ma1292BeforeUpload = ma1292Resident(ma1292FD, ma1292Size)
		if ma1292Evict {
			ma1292Discard(ma1292FD, ma1292Size)
		}
		ma1292AfterEviction = ma1292Resident(ma1292FD, ma1292Size)
	}
}
func TestMA1292SnapshotSidecarStorageReads(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, lane := range []struct {
		name    string
		n, size int
	}{
		{"single-resident", 1, 15 << 20}, {"single-cold", 1, 15 << 20}, {"single-evict", 1, 15 << 20},
	} {
		t.Run(lane.name, func(t *testing.T) {
			backend := ma1292Origin(t)
			for pair := range 4 {
				for arm := range 2 {
					mode := (pair + arm) % 2
					t.Run(fmt.Sprintf("%d/%d", pair, mode), func(t *testing.T) {
						root, e := os.MkdirTemp("../tmp", "fixture-")
						mustOK(t, e)
						t.Cleanup(func() { os.RemoveAll(root) })
						var fs syscall.Statfs_t
						mustOK(t, syscall.Statfs(root, &fs))
						if fs.Type != 0xef53 {
							t.Fatal("fixture is not on expected ext filesystem", fs.Type)
						}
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
						df22Init(t, root, backend, fmt.Sprintf("ma1292-%d-%d", pair, mode))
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
							copyClient.Transport = ma1292Delay{base}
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
						var pack packInfo
						for _, q := range s.packSnap().packs {
							if q.tier == tierCold {
								if pack.size != 0 {
									t.Fatal("expected one cold pack")
								}
								pack = q
							}
						}
						if pack.size == 0 {
							t.Fatal("missing cold pack")
						}
						local, e := os.OpenFile(pack.path, os.O_RDWR, 0)
						mustOK(t, e)
						defer local.Close()
						mustOK(t, local.Sync())
						ma1292FD, ma1292Size, ma1292Evict = local, int(pack.size), lane.name == "single-evict"
						if lane.name == "single-resident" {
							_, e = io.Copy(io.Discard, io.NewSectionReader(local, 0, pack.size))
							mustOK(t, e)
						} else {
							ma1292Discard(local, int(pack.size))
						}
						ma1292Initial = ma1292Resident(local, int(pack.size))
						if lane.name != "single-resident" && ma1292Initial > 1 {
							t.Fatal("cold fixture did not establish residence contrast", ma1292Initial, pack.size)
						}

						ma1292Enabled.Store(mode == 1)
						ma1292Source.Store(0)
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						ma1292Start = start
						ma1292Times = [3]int64{}
						ma1292IO = [5]int64{}
						ma1292IO[0] = ma1292ReadBytes()
						q, e := s.remoteOffload(opt)
						ma1292IO[4] = ma1292ReadBytes()
						if ma1292Evict && ma1292AfterEviction > 1 {
							t.Fatal("between-phase eviction did not establish contrast", ma1292BeforeUpload, ma1292AfterEviction)
						}

						mustOK(t, e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&y)
						source := ma1292Source.Load()
						expected := q.PackBytes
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
						t.Logf("lane=%s pair=%d mode=%d source=%d reads=%d body=%d verified=%d puts=%d gets=%d alloc=%d elapsed=%d prep=%d send=%d verify=%d publish=%d pages=%d initial=%d before_upload=%d after_eviction=%d prep_read=%d send_read=%d verify_read=%d publish_read=%d",
							lane.name, pair, mode, q.PackBytes, source, q.ObjectBytes, q.VerifyBytes, q.Remote.Puts, q.Remote.Gets, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds(), ma1292Times[0], ma1292Times[1]-ma1292Times[0], ma1292Times[2]-ma1292Times[1], elapsed.Nanoseconds()-ma1292Times[2], (ma1292Size+os.Getpagesize()-1)/os.Getpagesize(), ma1292Initial, ma1292BeforeUpload, ma1292AfterEviction, ma1292IO[1]-ma1292IO[0], ma1292IO[2]-ma1292IO[1], ma1292IO[3]-ma1292IO[2], ma1292IO[4]-ma1292IO[3])
					})
				}
			}
		})
	}
}
