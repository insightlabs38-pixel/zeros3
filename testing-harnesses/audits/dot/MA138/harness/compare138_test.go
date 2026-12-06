package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Saturate a domain with a stalled pipe. Any second writer must finish
// using only its own private span, before the first resumes or fails.
func TestMA138PrivateProgress(t *testing.T) {
	for _, shape := range []string{"credit-drain", "credit-break", "lease-drain", "lease-break"} {
		t.Run(shape, func(t *testing.T) {
			fail := strings.HasSuffix(shape, "break")
			if runtime.GOMAXPROCS(0) < 2 {
				t.Skip("parallel pack writer")
			}
			domain := newPackResidentCredits(3)
			domain.lease = strings.HasPrefix(shape, "lease")
			avail := func() int {
				if domain.lease {
					return int(domain.limit - domain.used.Load())
				}
				return len(domain.slots)
			}
			rd, wr, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer rd.Close()
			defer wr.Close()
			p := bytes.Repeat([]byte("01234567"), (3<<20)/8)
			digest := sha256.Sum256(p)
			blocked := make(chan error, 1)
			go func() {
				w := newPackWriter(wr)
				w.resident = domain
				w.Write(p)
				err := w.Flush()
				if err == nil && w.Sum() != digest {
					err = fmt.Errorf("wrong blocked writer digest")
				}
				w.close()
				wr.Close()
				blocked <- err
			}()
			deadline := time.Now().Add(3 * time.Second)
			for avail() > 0 && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if avail() != 0 {
				t.Fatal("stalled writer did not consume all shared credits")
			}
			f, err := os.CreateTemp(t.TempDir(), "late")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			late := make(chan error, 1)
			go func() {
				w := newPackWriter(f)
				w.resident = domain
				part := p[:packWriteBufBytes*3+67]
				w.Write(part)
				err := w.Flush()
				if err == nil && w.Sum() != sha256.Sum256(part) {
					err = fmt.Errorf("wrong late writer digest")
				}
				w.close()
				if err == nil {
					actual, e := os.ReadFile(f.Name())
					if e != nil || !bytes.Equal(part, actual) {
						err = fmt.Errorf("late writer bytes differ: %v", e)
					}
				}
				late <- err
			}()
			select {
			case err := <-late:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("late writer could not finish independently")
			}
			select {
			case err := <-blocked:
				t.Fatalf("blocked writer finished before pipe release: %v", err)
			default:
			}
			if avail() != 0 {
				t.Fatal("latency check lost the stalled queue")
			}
			if fail {
				rd.Close()
			} else {
				hash := sha256.New()
				n, e := io.Copy(hash, rd)
				if e != nil || n != int64(len(p)) || !bytes.Equal(digest[:], hash.Sum(nil)) {
					t.Fatal("restored pipe did not deliver original bytes", n, e)
				}
			}
			select {
			case err := <-blocked:
				if (err != nil) != fail {
					t.Fatal("wrong error after releasing pipe", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("blocked writer failed to resolve")
			}
			if avail() != cap(domain.slots) {
				t.Fatal("leaked shared credits")
			}
		})
	}
}

func TestMA138ResidentMatrix(t *testing.T) {
	mode := os.Getenv("ZS_MA138_CREDITS")
	if mode == "" {
		t.Skip("set ZS_MA138_CREDITS=legacy|16|32|112")
	}
	var domain *packResidentCredits
	if mode != "legacy" {
		n, err := strconv.Atoi(strings.TrimPrefix(mode, "lease"))
		if err != nil || n < 1 {
			t.Fatal("bad slot count", err)
		}
		domain = newPackResidentCredits(n)
		domain.lease = strings.HasPrefix(mode, "lease")
	}
	const jobs = 12
	short := bytes.Repeat([]byte("A1b2C3d4"), ((640<<10)+8)/8)
	long := bytes.Repeat([]byte("q9R8s7T6"), ((9<<20)+8)/8)
	ds, dl := sha256.Sum256(short), sha256.Sum256(long)
	type result struct {
		d     time.Duration
		err   error
		owned int
		short bool
	}
	got := make(chan result, jobs)
	root := t.TempDir()
	runtime.GC()
	runtime.GC()
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	defer func() { close(stop); wg.Wait() }()
	early := make(chan struct{})
	late := make(chan struct{})
	for i := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			isShort := i >= jobs/2
			ready := early
			buf, want := long, dl
			if isShort {
				ready = late
				buf, want = short, ds
			}
			<-ready
			t0 := time.Now()
			f, err := os.CreateTemp(root, "burst")
			if err != nil {
				got <- result{err: err}
				return
			}
			defer f.Close()
			w := newPackWriter(f)
			w.resident = domain
			defer w.close()
			w.Write(buf)
			err = w.Flush()
			if err == nil && w.Sum() != want {
				err = fmt.Errorf("job %d body hash differs", i)
			}
			if err == nil && os.Getenv("ZS_MA138_SYNC") != "0" {
				err = f.Sync()
			}
			latency := time.Since(t0)
			owned := 1 + len(w.free)
			got <- result{latency, err, owned, isShort}
			<-stop
		}()
	}
	t0 := time.Now()
	close(early)
	time.Sleep(2 * time.Millisecond)
	close(late)
	times := []int64{}
	owned := 0
	for range jobs {
		r := <-got
		if r.err != nil {
			t.Fatal(r.err)
		}
		if r.short {
			times = append(times, r.d.Microseconds())
		}
		owned += r.owned
	}
	wall := time.Since(t0).Microseconds()
	runtime.ReadMemStats(&m1)
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	extra, capacity := 0, 0
	if domain != nil {
		capacity = cap(domain.slots)
		extra = capacity - len(domain.slots)
		if domain.lease {
			extra = int(domain.used.Load())
		}
	}
	fmt.Printf("MATRIX138\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
		mode, os.Getenv("ZS_MA138_SYNC"), wall, (times[2]+times[3])/2, times[5],
		m1.HeapAlloc-m0.HeapAlloc, owned, extra, capacity)
}
