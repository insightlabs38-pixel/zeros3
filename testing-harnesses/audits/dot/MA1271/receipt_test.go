package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var ma1271Mode, ma1271Actual, ma1271ActualPeak atomic.Int64

func ma1271Peak(p *atomic.Int64, n int64) {
	for a := p.Load(); n > a; a = p.Load() {
		if p.CompareAndSwap(a, n) {
			return
		}
	}
}

type ma1271Pack struct {
	path string
	size int64
	sha  [32]byte
}

func TestMA1271LoopbackOrigin(t *testing.T) {
	if os.Getenv("MA1271_CHILD") != "1" {
		t.Skip("fixture subprocess only")
	}
	origin := newDF22Remote(t)
	fmt.Println("MA1271_LOOPBACK " + origin.url)
	if _, e := io.Copy(io.Discard, os.Stdin); e != nil {
		t.Fatal(e)
	}
}
func ma1271Origin(t *testing.T) *df22Remote {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA1271LoopbackOrigin$", "-test.v")
	command.Env = append(os.Environ(), "MA1271_CHILD=1")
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
			if u, ok := strings.CutPrefix(s.Text(), "MA1271_LOOPBACK "); ok {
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

func TestMA1271OrderedBurstPolicies(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	add := func(k string, body []byte) {
		_, e = s.PutObject("b", k, body, "application/octet-stream", nil)
		mustOK(t, e)
		s.sealSegments()
	}
	for i := range 22 {
		add(fmt.Sprintf("short-%d", i), genRandomBytes(int64(123810+i), 768<<10))
	}
	reach, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	_, e = s.repack(reach, repackOptions{MaxLivePercent: 100, TargetBytes: 256 << 10, ConsolidateBelow: 850 << 10, ConsolidateMin: 2})
	mustOK(t, e)
	for i := range 16 {
		add(fmt.Sprintf("medium-%d", i), genRandomBytes(int64(123850+i), 1200<<10))
	}
	for i := range 12 {
		add(fmt.Sprintf("wide-%d", i), genRandomBytes(int64(123870+i), 5<<20))
	}
	release, e := os.ReadFile("../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz")
	mustOK(t, e)
	add("foreground", release)
	mustOK(t, s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	origin := ma1271Origin(t)
	df22Init(t, root, origin, "ma1271")
	s, e = OpenStore(root)
	mustOK(t, e)
	var all []ma1271Pack
	for _, p := range s.packSnap().packs {
		if p.tier != tierCold {
			continue
		}
		f, e := os.Open(p.path)
		mustOK(t, e)
		sum := sha256.New()
		size, e := io.Copy(sum, f)
		mustOK(t, e)
		mustOK(t, f.Close())
		all = append(all, ma1271Pack{p.path, size, [32]byte(sum.Sum(nil))})
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	report, e := s.remoteOffload(opt)
	mustOK(t, e)
	if report.VerifyBytes != report.ObjectBytes {
		t.Fatal("offload proof incomplete")
	}
	var short, medium, wide []ma1271Pack
	for _, p := range all {
		if remoteBodyAt(p.path) == nil {
			continue
		}
		if p.size <= 512<<10 {
			short = append(short, p)
		} else if p.size < 2<<20 {
			medium = append(medium, p)
		} else if p.size > 4<<20 {
			wide = append(wide, p)
		}
	}
	if len(short) < 22 || len(medium) < 16 || len(wide) < 12 {
		t.Fatal("physical controls unavailable", len(short), len(medium), len(wide))
	}
	mustOK(t, s.Close())
	closeRemoteStore(root)
	phases := [][]ma1271Pack{short[:16], medium[:16], wide[:12]}
	for _, layout := range []string{"short-first", "wide-first", "short-only"} {
		t.Run(layout, func(t *testing.T) {
			old := debug.SetGCPercent(72)
			defer debug.SetGCPercent(old)
			for pair := range 3 {
				for arm := range 4 {
					mode := (pair + arm) % 4
					ma1271Mode.Store([...]int64{0, 1, 3, 4}[mode])
					s, e = OpenStore(root)
					mustOK(t, e)
					rs, e := remoteStoreFor(root)
					mustOK(t, e)
					runtime.GC()
					runtime.GC()
					var base, idle, first, second runtime.MemStats
					runtime.ReadMemStats(&base)
					ma1271ActualPeak.Store(0)
					r0 := rs.snapshot()
					started := time.Now()
					total := 0
					for phase := range 6 {
						cohort := phases[phase%len(phases)]
						if layout == "short-only" {
							cohort = phases[0]
						} else if layout == "wide-first" {
							cohort = phases[len(phases)-1-(phase%len(phases))]
						}
						var wg sync.WaitGroup
						reached := make(chan struct{}, len(cohort))
						resume := make(chan struct{})
						for _, p := range cohort {
							wg.Go(func() {
								f, e := openPackScan(p.path)
								if e != nil {
									reached <- struct{}{}
									t.Error(e)
									return
								}
								defer f.Close()
								h := sha256.New()
								first := make([]byte, 32<<10)
								n, e := f.Read(first)
								reached <- struct{}{}
								<-resume
								if e != nil || n == 0 {
									t.Errorf("first scan read %d %v", n, e)
									return
								}
								h.Write(first[:n])
								rest, e := io.Copy(h, f)
								if e != nil || rest+int64(n) != p.size || [32]byte(h.Sum(nil)) != p.sha {
									t.Errorf("physical scan differed: %v", e)
								}
							})
						}
						for range cohort {
							<-reached
						}
						close(resume)
						wg.Wait()
						total += len(cohort)
					}
					if remoteScanHeld.Load() != 0 || ma1271Actual.Load() != 0 {
						t.Fatal("window charge remained")
					}
					elapsed := time.Since(started)
					r1 := rs.snapshot()
					runtime.ReadMemStats(&idle)
					runtime.GC()
					runtime.ReadMemStats(&first)
					runtime.GC()
					runtime.ReadMemStats(&second)
					t.Logf("layout=%s pair=%d mode=%d scans=%d leased=%d beforegc=%d onegc=%d twogc=%d alloc=%d auto=%d gets=%d bytes=%d elapsed=%d", layout, pair, mode, total, ma1271ActualPeak.Load(),
						int64(idle.HeapAlloc)-int64(base.HeapAlloc), int64(first.HeapAlloc)-int64(base.HeapAlloc), int64(second.HeapAlloc)-int64(base.HeapAlloc), idle.TotalAlloc-base.TotalAlloc, idle.NumGC-base.NumGC, r1.Gets-r0.Gets, r1.GetBytes-r0.GetBytes, elapsed.Nanoseconds())
					mustOK(t, s.Close())
					closeRemoteStore(root)
				}
			}
		})
	}
}
