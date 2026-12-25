package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df183Serve serves dir as `zeros3 serve -maintenance gc` does, with a front that can move the store.
func df183Serve(t *testing.T, dir string) (*serveFront, syncClientConfig, func()) {
	t.Helper()
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	open := func(dir string) (_ *served, err error) {
		lock, err := acquireStoreLock(dir, false)
		if err != nil {
			return nil, err
		}
		sealed := handoffReadOnlyReason(dir) != ""
		s, err := openStoreWith(dir, !sealed, true, !sealed)
		if err != nil {
			lock.release()
			return nil, err
		}
		if !sealed {
			opt := defaultMaintOptions()
			opt.Repack = false
			if err := s.startMaintenanceWith(opt, 50*time.Millisecond, -1, nil); err != nil {
				return nil, err
			}
			s.startHealing()
		}
		return &served{store: s, srv: NewServer(s, creds, "us-east-1"), release: lock.release}, nil
	}
	v, err := open(dir)
	mustOK(t, err)
	f := newServeFront(v, open)
	hs := httptest.NewServer(f)
	return f, syncClientConfig{Endpoint: hs.URL, Creds: creds, Region: "us-east-1"}, func() { hs.Close(); f.close() }
}

func df183Do(cfg syncClientConfig, method, key string, body []byte) ([]byte, error) {
	resp, got, err := cfg.signAndDo(context.Background(), method, "/b/"+key, body, nil)
	if err == nil && resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("status %d: %s", resp.StatusCode, got)
	}
	return got, err
}

func df183Get(t testing.TB, cfg syncClientConfig, key string, want []byte) {
	t.Helper()
	if got, err := df183Do(cfg, "GET", key, nil); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s: %d bytes, want %d: %v", key, len(got), len(want), err)
	}
}

// A store moves twice under readers and writers that never see a failure, while a download that began before the first move
// goes on. Every acknowledged write is in the last directory and each older one takes no writer.
func TestDF183MoveUnderClients(t *testing.T) {
	x := df142Store(t)
	long := df142Body(183, 40<<20)
	f, cfg, stop := df183Serve(t, x.dir)
	if _, err := df183Do(cfg, "PUT", "long", long); err != nil {
		t.Fatal(err)
	}
	resp, err := cfg.signAndDoStream(context.Background(), "GET", "/b/long", nil, nil)
	mustOK(t, err)
	defer resp.Body.Close()
	head := make([]byte, 1<<20)
	if _, err := io.ReadFull(resp.Body, head); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	done := make(chan struct{})
	var mu sync.Mutex
	acked := map[string][]byte{}
	for g := range 4 {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
				}
				key, body := fmt.Sprintf("w%d-%d", g, i), df142Body(uint64(1000*g+i), 1+(i*7919)%60000)
				if g < 2 {
					if _, err := df183Do(cfg, "PUT", key, body); err != nil {
						t.Errorf("a write failed: %v", err)
						return
					}
					mu.Lock()
					acked[key] = body
					mu.Unlock()
					time.Sleep(time.Millisecond)
				} else if got, err := df183Do(cfg, "GET", "big", nil); err != nil || !bytes.Equal(got, x.bodies["big"]) {
					t.Errorf("a read failed: %v", err)
					return
				}
			}
		})
	}
	dirs := []string{x.dir, filepath.Join(t.TempDir(), "D1"), filepath.Join(t.TempDir(), "D2")}
	for i, d := range dirs[1:] {
		time.Sleep(50 * time.Millisecond)
		rep, err := HandoffMoveLive(context.Background(), cfg, dirs[i], d, handoffDrainWait, func(l string) { t.Log(l) })
		if err != nil {
			t.Fatal(err)
		}
		if rep.State != handoffOwner || rep.Epoch != uint64(i+1) || rep.ProvenAheadBytes == 0 || rep.WritePauseMs <= 0 {
			t.Errorf("move %d: %+v", i, rep)
		}
		t.Logf("%d of %d bytes proven ahead, writes waited %.0f ms", rep.ProvenAheadBytes, rep.Bytes, rep.WritePauseMs)
	}
	time.Sleep(50 * time.Millisecond)
	close(done)
	wg.Wait()
	rest, err := io.ReadAll(resp.Body)
	if err != nil || !bytes.Equal(append(head, rest...), long) {
		t.Errorf("the download that spanned both moves: %d bytes, %v", len(head)+len(rest), err)
	}
	if got := f.cur.Load().store.root; got != dirs[2] {
		t.Errorf("served from %s", got)
	}
	stop()
	x.history = 0
	s, err := OpenStoreShared(dirs[2])
	mustOK(t, err)
	for k, b := range acked {
		if got, err := df142Read(s, "b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("lost %s: %v", k, err)
		}
	}
	if len(acked) == 0 {
		t.Error("nothing was written")
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Errorf("the destination: %+v %v", res, err)
	}
	h, _ := s.snapshotHistory()
	s.Close()
	x.history = len(h)
	x.check(t, dirs[2])
	df142Refuses(t, dirs[0])
	df142Refuses(t, dirs[1])
}

// Each failure before the commit leaves the source the writer, in the same process, and the held writes run on it. After the
// commit the source only reads.
func TestDF183FailuresKeepOneWriter(t *testing.T) {
	x := df142Store(t)
	dst := filepath.Join(t.TempDir(), "D")
	var cfg syncClientConfig
	var appears atomic.Bool
	held := make(chan error, 1)
	withTestHook(t, func(p string) { // set before the server runs, since it reads the hook all the time
		if !appears.Load() {
			return
		}
		switch p {
		case hookHandoffPaused:
			go func() { _, err := df183Do(cfg, "PUT", "held", []byte("held")); held <- err }()
		case hookHandoffVerified:
			t.Error("verified fires after the check of the destination")
		case hookHandoffCopied:
			os.WriteFile(dst, nil, 0o600)
		}
	})
	f, c, stop := df183Serve(t, x.dir)
	cfg = c
	move := func() (HandoffReport, error) {
		return HandoffMoveLive(context.Background(), cfg, x.dir, dst, 100*time.Millisecond, nil)
	}
	writable := func(what, key string) {
		t.Helper()
		if h, err := readHandoff(x.dir); h != nil || err != nil {
			t.Fatalf("%s left a record: %+v %v", what, h, err)
		}
		if _, err := df183Do(cfg, "PUT", key, []byte(key)); err != nil {
			t.Fatalf("%s: the source takes no write: %v", what, err)
		}
		df183Get(t, cfg, key, []byte(key))
		df183Get(t, cfg, "big", x.bodies["big"])
	}

	// A write in progress outlasts the wait.
	pr, pw := io.Pipe()
	slow := make(chan error, 1)
	go func() {
		req := httptest.NewRequest("PUT", "/b/slow", pr)
		req.ContentLength = 10
		req.Header.Set("X-Amz-Content-Sha256", "UNSIGNED-PAYLOAD")
		mustOK(t, signSigV4Request(req, cfg.Creds, cfg.Region, "UNSIGNED-PAYLOAD", time.Now()))
		w := httptest.NewRecorder()
		f.ServeHTTP(w, req)
		slow <- map[bool]error{false: errors.New(w.Body.String())}[w.Code == 200]
	}()
	pw.Write([]byte("01234"))
	if _, err := move(); err == nil || !strings.Contains(err.Error(), "did not finish") {
		t.Fatalf("a move went past a write in progress: %v", err)
	}
	pw.Write([]byte("56789"))
	pw.Close()
	if err := <-slow; err != nil {
		t.Fatal(err)
	}
	df183Get(t, cfg, "slow", []byte("0123456789"))
	writable("the drain limit", "after-drain")

	// The destination appears before the commit: one held write must succeed on the source.
	appears.Store(true)
	if _, err := move(); err == nil || !strings.Contains(err.Error(), "takes writes again") {
		t.Fatalf("a move over an existing file: %v", err)
	}
	appears.Store(false)
	if err := <-held; err != nil {
		t.Fatalf("the held write: %v", err)
	}
	df183Get(t, cfg, "held", []byte("held"))
	writable("a failed proof", "after-exists")
	os.Remove(dst)

	// Another command holds the store (as `repair` does): refused before the record.
	lock, err := acquireStoreLock(x.dir, false)
	mustOK(t, err)
	if _, err := move(); err == nil {
		t.Fatal("moved a store another command works on")
	}
	lock.release()
	writable("a store in use", "after-lock")

	// Committed, but the destination does not open: reads go on, nothing writes to either directory.
	open := f.open
	f.open = func(string) (*served, error) { return nil, errors.New("no") }
	if _, err := move(); err == nil || !strings.Contains(err.Error(), "committed") {
		t.Fatalf("a destination that does not open: %v", err)
	}
	df183Get(t, cfg, "held", []byte("held"))
	if _, err := df183Do(cfg, "PUT", "no", []byte("no")); err == nil || !strings.Contains(err.Error(), "handed off") {
		t.Fatalf("a handed-off store took a write: %v", err)
	}
	// The same command against the same server resolves it.
	f.open = open
	old, reader := f.cur.Load().store, f.all.enter() // a read in progress keeps the source open
	rep, err := move()
	if err != nil || rep.State != handoffOwner {
		t.Fatalf("the rerun: %+v %v", rep, err)
	}
	time.Sleep(50 * time.Millisecond)
	if got, err := df142Read(old, "b", "held"); err != nil || string(got) != "held" {
		t.Fatalf("the source was closed under its reader: %q %v", got, err)
	}
	f.all.exit(reader)
	f.retired.Wait()
	if _, err := df142Read(old, "b", "held"); !errors.Is(err, errStoreClosed) {
		t.Fatalf("the source stays open without a reader: %v", err)
	}
	if _, err := df183Do(cfg, "PUT", "new", []byte("new")); err != nil {
		t.Fatal(err)
	}
	stop()
	df142Expect(t, dst, "new", []byte("new"))
	df142Refuses(t, x.dir)
}

// Only who can read the staging directory can move the store, and a request names no other path.
func TestDF183Authority(t *testing.T) {
	x := df142Store(t)
	f, cfg, stop := df183Serve(t, x.dir)
	defer stop()
	dst := filepath.Join(t.TempDir(), "D")
	post := func(cfg syncClientConfig, body string) (int, string) {
		t.Helper()
		resp, got, err := cfg.signAndDo(context.Background(), "POST", zeros3HandoffPath, []byte(body), nil)
		mustOK(t, err)
		return resp.StatusCode, string(got)
	}
	ask := fmt.Sprintf(`{"dest":%q,"instance":"%032d","wait_ms":100}`, dst, 0)
	if _, got := post(cfg, ask); !strings.Contains(got, `"error"`) {
		t.Errorf("moved without a staging directory: %s", got)
	}
	src, err := handoffPath(x.dir)
	mustOK(t, err)
	st, err := handoffStage(dst+handoffStageSuffix, src, dst, f.cur.Load().store.formatSnapshot().StoreID)
	mustOK(t, err)
	if _, got := post(cfg, ask); !strings.Contains(got, `"error"`) {
		t.Errorf("moved with a wrong instance: %s", got)
	}
	bad := cfg
	bad.Creds.SecretAccessKey = "x"
	if code, _ := post(bad, strings.Replace(ask, strings.Repeat("0", 32), st.Instance, 1)); code != http.StatusForbidden {
		t.Errorf("a wrong signature: %d", code)
	}
	f.busy = "mounts"
	if _, got := post(cfg, strings.Replace(ask, strings.Repeat("0", 32), st.Instance, 1)); !strings.Contains(got, "mounts") {
		t.Errorf("moved below a mount: %s", got)
	}
	if h, err := readHandoff(x.dir); h != nil || err != nil {
		t.Errorf("a refused request changed the store: %+v %v", h, err)
	}
	if _, err := os.Lstat(dst); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused request made %s", dst)
	}
	// A server without a front does not know the operation.
	plain := httptest.NewServer(f.cur.Load().srv)
	defer plain.Close()
	old := cfg
	old.Endpoint = plain.URL
	if code, _ := post(old, ask); code == http.StatusOK {
		t.Error("a plain server answered a handoff")
	}
}

// TestDF183Child serves a store, writes to it, moves it and ends at a step.
func TestDF183Child(t *testing.T) {
	spec := strings.Split(os.Getenv("ZEROS3_DF183_CHILD"), "|")
	if len(spec) != 3 {
		return // only as a child process
	}
	dir, dst, point := spec[0], spec[1], spec[2]
	f, cfg, _ := df183Serve(t, dir)
	_ = f
	var on atomic.Bool
	withTestHook(t, func(p string) {
		if on.Load() && p == point {
			os.Exit(7)
		}
	})
	var out sync.Mutex
	for g := range 3 {
		go func() {
			for i := 0; ; i++ {
				key := fmt.Sprintf("c%d-%d-%d", os.Getpid(), g, i)
				if _, err := df183Do(cfg, "PUT", key, []byte(key)); err == nil {
					out.Lock()
					fmt.Println("acked", key)
					out.Unlock()
				}
			}
		}()
	}
	time.Sleep(30 * time.Millisecond)
	on.Store(true)
	_, err := HandoffMoveLive(context.Background(), cfg, dir, dst, handoffDrainWait, nil)
	fmt.Println("no crash", err)
}

// The process dies at each step of a live move under writers. Rerunning the move, stopped or by a server started again on the
// source, ends with one writer that has every acknowledged write.
func TestDF183Crash(t *testing.T) {
	for i, point := range []string{hookHandoffPaused, hookHandoffRecorded, hookHandoffSealed, hookHandoffCopied, hookHandoffVerified,
		hookHandoffCommitted, hookHandoffUnfenced, hookHandoffActivated, hookHandoffSwitched} {
		t.Run(point, func(t *testing.T) {
			t.Parallel()
			x := df142Store(t)
			dst := filepath.Join(t.TempDir(), "D")
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF183Child$")
			cmd.Env = append(os.Environ(), "ZEROS3_DF183_CHILD="+x.dir+"|"+dst+"|"+point)
			out, err := cmd.CombinedOutput()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != 7 {
				t.Fatalf("child: %v\n%s", err, out)
			}
			var acked []string
			for sc := bufio.NewScanner(bytes.NewReader(out)); sc.Scan(); {
				if k, ok := strings.CutPrefix(sc.Text(), "acked "); ok {
					acked = append(acked, k)
				}
			}
			if i%2 == 0 {
				_, err = HandoffMove(x.dir, dst, false)
			} else {
				_, cfg, stop := df183Serve(t, x.dir)
				df183Get(t, cfg, "big", x.bodies["big"])
				_, err = HandoffMoveLive(context.Background(), cfg, x.dir, dst, handoffDrainWait, nil)
				if err == nil {
					_, err = df183Do(cfg, "PUT", "after", []byte("after"))
				}
				stop()
			}
			if err != nil {
				t.Fatal(err)
			}
			s, err := OpenStore(dst)
			mustOK(t, err)
			for _, k := range acked {
				if got, err := df142Read(s, "b", k); err != nil || string(got) != k {
					t.Fatalf("lost %s: %v", k, err)
				}
			}
			if res, err := s.Verify(true); err != nil || !res.OK() || len(acked) == 0 {
				t.Errorf("%d acked; %+v %v", len(acked), res, err)
			}
			s.Close()
			df142Refuses(t, x.dir)
		})
	}
}

// What a live move does not read again: only files that no one touched since they were proven, and of a file that grew only
// the part that was proven and is still the source's.
func TestDF183SeenTrustsNothingThatChanged(t *testing.T) {
	src, stage := t.TempDir(), t.TempDir()
	path := func(d, n string) string { return filepath.Join(d, n) }
	write := func(d, n string, b []byte) { t.Helper(); mustOK(t, os.WriteFile(path(d, n), b, 0o600)) }
	body := df142Body(1, 300_000)
	names := []string{"same", "grown", "rewritten", "staged", "rotten"}
	for _, n := range names {
		write(src, n, body)
	}
	seen := &handoffSeen{m: map[string]handoffProven{}}
	pass := func(online bool) (map[string]handoffFile, HandoffReport) {
		t.Helper()
		var rep HandoffReport
		out := map[string]handoffFile{}
		for _, n := range names {
			fi, err := os.Stat(path(src, n))
			mustOK(t, err)
			f := handoffFile{rel: n, size: fi.Size(), mode: 0o600, mtime: fi.ModTime()}
			buf := make([]byte, 1<<16)
			if online {
				mustOK(t, seen.stage(src, stage, &f, buf, &rep))
			} else {
				mustOK(t, handoffTransfer(src, stage, &f, buf, &rep, seen))
				mustOK(t, handoffProve(stage, &f, buf, &rep))
			}
			out[n] = f
		}
		return out, rep
	}
	pass(true)
	if id := seen.m["same"].src; id != (fileIdent{}) {
		t.Fatal("a file written just now was trusted by its times")
	}
	time.Sleep(handoffSettle + 100*time.Millisecond)
	pass(true) // settled
	if id := seen.m["same"].src; id == (fileIdent{}) {
		t.Fatal("a settled file was not remembered")
	}
	if _, rep := pass(false); rep.SourceReadBytes != 0 || rep.VerifiedBytes != 0 || rep.CopiedBytes != 0 {
		t.Errorf("nothing changed, but %+v", rep)
	}

	keep := func(d, n string, b []byte) { // same size and times: only the change time tells
		t.Helper()
		fi, err := os.Stat(path(d, n))
		mustOK(t, err)
		write(d, n, b)
		mustOK(t, os.Chtimes(path(d, n), fi.ModTime(), fi.ModTime()))
	}
	other := bytes.Clone(body)
	other[150_000] ^= 1
	write(src, "grown", append(bytes.Clone(body), "tail"...))
	keep(src, "rewritten", other)
	keep(stage, "staged", other)
	write(src, "rotten", append(bytes.Clone(other), "tail"...)) // longer, but not an extension
	got, rep := pass(false)
	if !got["same"].seen || got["grown"].from != int64(len(body)) || got["rewritten"].seen || got["staged"].seen || got["rotten"].from != 0 {
		t.Errorf("%+v", got)
	}
	if want := int64(4 + 3*len(body) + 4); rep.CopiedBytes != want || rep.VerifiedBytes != want {
		t.Errorf("copied %d, verified %d, want %d", rep.CopiedBytes, rep.VerifiedBytes, want)
	}
	for _, n := range names {
		a, err := os.ReadFile(path(src, n))
		mustOK(t, err)
		b, err := os.ReadFile(path(stage, n))
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s: the staged copy differs (%v)", n, err)
		}
		if sum := got[n].sum; sum != sha256Sum(a) {
			t.Errorf("%s: wrong digest", n)
		}
	}
}
