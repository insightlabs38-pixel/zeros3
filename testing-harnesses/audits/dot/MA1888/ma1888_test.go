//go:build linux

package main

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1888SharedOrSeparateVerify(t *testing.T) {
	kind := os.Getenv("MA1879_LAYOUT")
	if kind != "raw" && kind != "deflate" {
		t.Fatal("bad layout", kind)
	}
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("absent known source fixture")
	}
	const packs, perPack, width = 16, 32, 65536
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	expected := make([][]byte, packs)
	for i := range packs {
		var comp *packCompressor
		if kind == "deflate" {
			comp = newPackCompressor()
		}
		b, e := s.newPackBuilder(tierHot, comp, perPack)
		mustOK(t, e)
		var ing ingestResult
		var obj []byte
		for j := range perPack {
			chunk := make([]byte, width)
			off := (i*210511 + j*40193) % (len(source) - width)
			copy(chunk, source[off:off+width])
			binary.LittleEndian.PutUint64(chunk[:8], uint64(i*1000+j))
			sum := sha256.Sum256(chunk)
			b.Add(sum, chunk)
			ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: width})
			obj = append(obj, chunk...)
		}
		path, entries, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPack(tierHot, path, entries)
		mustOK(t, e)
		ing.size = int64(len(obj))
		ing.objSHA256 = sha256.Sum256(obj)
		ing.etagMD5 = md5.Sum(obj)
		_, e = s.commitIngested("b", fmt.Sprintf("o-%02d", i), ing, "application/octet-stream", nil, putCondition{})
		mustOK(t, e)
		expected[i] = bytes.Clone(obj[width-2048 : width+2048])
	}
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	h, sig := newTestServerAndSignerFor(t, s)
	plainExpected, e := s.Verify(true)
	mustOK(t, e)
	if !plainExpected.OK() || plainExpected.CurrentRootCount != packs {
		t.Fatal("invalid initial fixture", plainExpected)
	}
	stamp, e := json.Marshal(plainExpected)
	mustOK(t, e)
	verify := func() (VerifyResult, error) { return s.Verify(true) }
	var finish func()
	if os.Getenv("MA1888_SEPARATE") == "1" {
		verify, finish = ma1888Child(t, root)
		defer finish()
	}

	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	var active atomic.Bool
	var invalid atomic.Int64
	type sample struct {
		ns, releaseNS, scheduledNS int64
		active                     bool
	}
	const lanes = 2
	const reqs = 112
	samples := make([]sample, lanes*reqs)
	start := make(chan struct{})
	var epoch time.Time
	var ready sync.WaitGroup
	ready.Add(lanes)
	var done sync.WaitGroup
	done.Add(lanes)
	for lane := range lanes {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			for j := range reqs {
				due := epoch.Add(time.Duration(j)*3200*time.Microsecond + time.Duration(lane)*400*time.Microsecond)
				if delay := time.Until(due); delay > 0 {
					time.Sleep(delay)
				}
				i := (j*7 + lane) % packs
				uri := fmt.Sprintf("/b/o-%02d", i)
				q := httptest.NewRequest(http.MethodGet, uri, nil)
				q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", width-2048, width+2047))
				signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				during := active.Load()
				begin := time.Now()
				h.ServeHTTP(w, q)
				slot := lane*reqs + j
				end := time.Now()
				samples[slot] = sample{end.Sub(begin).Nanoseconds(), begin.Sub(due).Nanoseconds(), end.Sub(due).Nanoseconds(), during && active.Load()}
				if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), expected[i]) {
					invalid.Add(1)
				}
			}
		}()
	}
	ready.Wait()
	stop := make(chan time.Time, 1)
	go func() { done.Wait(); stop <- time.Now() }()
	begin := time.Now()
	epoch = begin
	close(start)
	const gap = 150 * time.Millisecond
	var started, completed []time.Time
	var maxLate int64
	var workNS int64
	for i := range 3 {
		due := begin.Add(time.Duration(i) * gap)
		if left := time.Until(due); left > 0 {
			time.Sleep(left)
		}
		start := time.Now()
		started = append(started, start)
		maxLate = max(maxLate, start.Sub(due).Nanoseconds())
		active.Store(true)
		report, e := verify()
		mustOK(t, e)
		active.Store(false)
		end := time.Now()
		workNS += end.Sub(start).Nanoseconds()
		b, e := json.Marshal(report)
		mustOK(t, e)
		if !bytes.Equal(stamp, b) {
			t.Errorf("deep report differed during valid reads")
		}
		completed = append(completed, end)
	}
	readerEnded := <-stop
	clientNS := readerEnded.Sub(begin).Nanoseconds()
	startsBeforeReadersEnded, passesBeforeReadersEnded := 0, 0
	for _, m := range started {
		if !m.After(readerEnded) {
			startsBeforeReadersEnded++
		}
	}
	for _, m := range completed {
		if !m.After(readerEnded) {
			passesBeforeReadersEnded++
		}
	}
	runtime.ReadMemStats(&z)
	if invalid.Load() != 0 {
		t.Fatal("signed reads differed", invalid.Load())
	}
	all, overlapping := make([]int64, 0, len(samples)), make([]int64, 0, len(samples))
	scheduled, releases := make([]int64, 0, len(samples)), make([]int64, 0, len(samples))
	for _, v := range samples {
		scheduled = append(scheduled, v.scheduledNS)
		releases = append(releases, v.releaseNS)
		all = append(all, v.ns)
		if v.active {
			overlapping = append(overlapping, v.ns)
		}
	}
	if len(overlapping) < 16 {
		t.Fatal("insufficient sampled overlap", kind, len(overlapping))
	}
	slices.Sort(all)
	slices.Sort(scheduled)
	slices.Sort(releases)
	slices.Sort(overlapping)
	p95 := func(x []int64) int64 { return x[(95*len(x)-1)/100] }
	t.Logf("MA1888 row layout=%s verify_work_ns=%d client_ns=%d passes=%d starts_while_clients=%d passes_while_clients=%d start_late_max_ns=%d service_p95_ns=%d scheduled_p95_ns=%d release_p95_ns=%d overlap_p95_ns=%d overlap=%d reads=%d alloc=%d mallocs=%d", kind, workNS, clientNS, len(completed), startsBeforeReadersEnded, passesBeforeReadersEnded, maxLate, p95(all), p95(scheduled), p95(releases), p95(overlapping), len(overlapping), len(all), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
}

// The maintenance child sees the same frozen directory and opens its own
// read handle. It performs the engine's complete Verify, not a model.
func TestMA1888Child(t *testing.T) {
	root := os.Getenv("MA1888_CHILD_ROOT")
	if root == "" {
		t.Skip("parent-only child")
	}
	s, e := OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	fmt.Println("READY")
	r := bufio.NewScanner(os.Stdin)
	for r.Scan() {
		if r.Text() != "verify" {
			t.Fatal("unexpected parent message")
		}
		rep, e := s.Verify(true)
		mustOK(t, e)
		data, e := json.Marshal(rep)
		mustOK(t, e)
		fmt.Printf("RESULT %s\n", data)
	}
	mustOK(t, r.Err())
}

func ma1888Child(t *testing.T, root string) (func() (VerifyResult, error), func()) {
	cmd := exec.Command(os.Args[0], "-test.short", "-test.run", "^TestMA1888Child$", "-test.timeout", "90s")
	cmd.Env = append(os.Environ(), "MA1888_CHILD_ROOT="+root)
	cmd.Stderr = os.Stderr
	in, e := cmd.StdinPipe()
	mustOK(t, e)
	out, e := cmd.StdoutPipe()
	mustOK(t, e)
	mustOK(t, cmd.Start())
	scanner := bufio.NewScanner(out)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	if !scanner.Scan() || scanner.Text() != "READY" {
		in.Close()
		cmd.Wait()
		t.Fatalf("child unavailable: %q %v", scanner.Text(), scanner.Err())
	}
	run := func() (VerifyResult, error) {
		var v VerifyResult
		if _, e := fmt.Fprintln(in, "verify"); e != nil {
			return v, e
		}
		if !scanner.Scan() {
			return v, fmt.Errorf("child returned no report: %v", scanner.Err())
		}
		p, ok := strings.CutPrefix(scanner.Text(), "RESULT ")
		if !ok {
			return v, fmt.Errorf("unexpected child response: %s", scanner.Text())
		}
		e := json.Unmarshal([]byte(p), &v)
		return v, e
	}
	done := func() {
		in.Close()
		for scanner.Scan() {
		}
		mustOK(t, cmd.Wait())
	}
	return run, done
}
