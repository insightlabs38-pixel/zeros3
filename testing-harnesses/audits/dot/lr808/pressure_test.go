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
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const lr808Count = 224
const lr808Size = 96 << 10

func TestLR808Fixture(t *testing.T) {
	dir := os.Getenv("LR808_BUILD")
	if dir == "" {
		t.Skip("only the native launcher creates the immutable fixture")
	}
	s, want := df72Segments(t, dir, lr808Count, lr808Size, df72Text)
	mustOK(t, s.Close())
	if len(want) != lr808Count {
		t.Fatal("incomplete corpus")
	}
}

func TestLR808OptionalReadPressure(t *testing.T) {
	mode := os.Getenv("LR808_PRESSURE")
	if mode == "" {
		t.Skip("native workload controls not set")
	}
	g1CDCSpecific(t, "raw-pack optional compression and exact signed responses")
	fixture := os.Getenv("LR808_FIXTURE")
	if fixture == "" {
		t.Fatal("missing frozen fixture")
	}
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", fixture, dir).Run())
	s := b4OpenMaint(t, dir)
	defer s.Close()
	want := make(map[string][]byte, lr808Count)
	for i := range lr808Count {
		want[fmt.Sprintf("k%04d", i)] = df72Text(i, lr808Size)
	}
	server, signer := newTestServerAndSignerFor(t, s)
	clients := 1
	gap := 1200 * time.Microsecond
	if mode == "burst" {
		clients = 4
		gap = 650 * time.Microsecond
	}
	if mode == "quiet" {
		clients = 0
	}
	type query struct {
		req    *http.Request
		answer []byte
		key    string
	}
	var traces [4][]query
	for c := 0; c < clients; c++ {
		for i := 0; i < 320; i++ {
			key := fmt.Sprintf("k%04d", (c*81+i*71)%lr808Count)
			req, p, q := mustAuthTestRequest("GET", "/b/"+key, nil)
			answer := want[key]
			if i%5 != 0 {
				a := (i % 7) * 1024
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+4095))
				answer = answer[a : a+4096]
			}
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			traces[c] = append(traces[c], query{req, answer, key})
		}
	}
	type receipt struct {
		sched   time.Time
		latency time.Duration
		exact   bool
	}
	all := make([][]receipt, clients)
	var wg sync.WaitGroup
	anchor := time.Now().Add(20 * time.Millisecond)
	for c := 0; c < clients; c++ {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			for i, q := range traces[c] {
				planned := anchor.Add(time.Duration(i)*gap + time.Duration(c)*gap/4)
				if w := time.Until(planned); w > 0 {
					time.Sleep(w)
				}
				rec := httptest.NewRecorder()
				server.ServeHTTP(rec, q.req)
				expected := 200
				if q.req.Header.Get("Range") != "" {
					expected = 206
				}
				all[c] = append(all[c], receipt{planned, time.Since(planned), rec.Code == expected && bytes.Equal(rec.Body.Bytes(), q.answer)})
			}
		}(c)
	}
	if w := time.Until(anchor.Add(8 * time.Millisecond)); w > 0 {
		time.Sleep(w)
	}
	o := df72TestOpts()
	o.TargetBytes = 1024 << 10
	o.MaxSourcePacks = 0
	cpu0, start := df72CPU(), time.Now()
	rep, e := s.maintainOnline(context.Background(), o)
	end := time.Now()
	cpu := df72CPU() - cpu0
	wg.Wait()
	mustOK(t, e)
	if rep.PacksWritten == 0 || rep.RawProbeBytes == 0 {
		t.Fatal("no optional work", rep.PacksWritten, rep.RawProbeBytes, rep.Deferred)
	}
	var v []int64
	var samples []string
	for c, a := range all {
		for i, r := range a {
			if !r.exact {
				t.Fatal("signed response mismatch")
			}
			if !r.sched.Before(start) && r.sched.Before(end) {
				v = append(v, r.latency.Nanoseconds())
				samples = append(samples, fmt.Sprintf("%d:%d", c*320+i, r.latency.Nanoseconds()))
			}
		}
	}
	slices.Sort(v)
	if clients != 0 && len(v) < 48 {
		t.Fatal("too few overlapping arrivals", len(v), end.Sub(start))
	}
	if clients > 0 && rep.OptionalNarrowed == 0 {
		t.Fatal("did not pressure the optional fanout", rep)
	}
	var p50, p95, p99 int64
	if len(v) > 0 {
		p50 = v[(len(v)-1)/2]
		p95 = v[(len(v)-1)*95/100]
		p99 = v[(len(v)-1)*99/100]
	}
	rr, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	var ids []string
	for _, p := range s.packUsagesLive(rr.liveSet()) {
		ids = append(ids, p.Tier+"/"+p.ID)
	}
	slices.Sort(ids)
	hash := sha256.New()
	for _, id := range ids {
		io.WriteString(hash, id)
		io.WriteString(hash, "\n")
	}
	fmt.Fprintf(hash, "%d/%d/%d/%d", rep.PacksWritten, rep.PacksRetired, rep.BytesWritten, rep.RawProbeBytes)
	mustOK(t, s.Close())
	after, e := OpenStore(dir)
	mustOK(t, e)
	defer after.Close()
	b4Check(t, after, want)
	t.Logf("LR808 pressure=%s policy=%s pair=%s wall_ns=%d cpu_ns=%d p50_ns=%d p95_ns=%d p99_ns=%d n=%d narrowed=%d middle=%d size=%d sha256=%x",
		mode, os.Getenv("LR808_LABEL"), os.Getenv("LR808_PAIR"), end.Sub(start).Nanoseconds(), cpu.Nanoseconds(), p50, p95, p99, len(v), rep.OptionalNarrowed, lr808TwoWorkerWindows.Load(), rep.BytesWritten, hash.Sum(nil))
	if len(samples) > 0 {
		t.Logf("LR808 samples pressure=%s policy=%s pair=%s %s", mode, os.Getenv("LR808_LABEL"), os.Getenv("LR808_PAIR"), strings.Join(samples, ","))
	}
}
