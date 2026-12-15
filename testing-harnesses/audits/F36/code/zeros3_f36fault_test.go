//go:build f36lab

// F36 fault and crash-window tests for remote object cleaning (rewrite of a
// partially dead remote object, verify, retire, collect). Research only:
// lab hooks from patches/lab-hooks.patch. Run:
//
//	go test -tags f36lab -run 'TestF36Fault|TestF36Crash|TestF36Reader|TestF36Damage' -v
//
// Every scenario ends with the same checks: every current key reads back
// byte-exact (content hash), deep verify is clean, and after fault-free
// passes the remote holds no object that no sidecar names.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type f36Fix struct {
	dir string
	r   *df22Remote
	mw  *f36MW
	cur map[string][]byte
}

// f36FaultFixture builds a store whose remote objects are partly dead:
// 12 keys of 400 KB written in 3 sealed bursts (one or more remote objects
// each), then 8 of them overwritten and history pruned to the current
// version, with remote cleaning off. The store is closed on return.
func f36FaultFixture(t *testing.T, mw *f36MW) *f36Fix {
	t.Helper()
	r := f36NewRemote(t, mw)
	dir := t.TempDir()
	s0, err := OpenStore(dir)
	f36Must(t, err)
	f36Must(t, s0.CreateBucket("b"))
	f36Must(t, s0.Close())
	df22Init(t, dir, r, "f36")
	f36Must(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	f36RemotePolicy = func(f36RemoteObject) bool { return false }
	t.Cleanup(func() { f36RemotePolicy, f36Usages, f36Selected = nil, nil, nil })
	s, err := openStoreWith(dir, true, true, true)
	f36Must(t, err)
	rng := rand.New(rand.NewPCG(36, 36))
	cur := map[string][]byte{}
	put := func(keys []int) {
		for _, i := range keys {
			k := fmt.Sprintf("k%02d", i)
			cur[k] = f36Rand(rng, f36FixSize())
			_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
			f36Must(t, err)
		}
		s.sealSegments()
		f36Converge(t, s)
	}
	put([]int{0, 1, 2, 3})
	put([]int{4, 5, 6, 7})
	put([]int{8, 9, 10, 11})
	put([]int{0, 1, 4, 5, 8, 9, 2, 6})
	s.maintPruneHistory(0)
	s.sealSegments()
	f36Converge(t, s)
	f36Must(t, s.Close())
	closeRemoteStore(dir)
	return &f36Fix{dir: dir, r: r, mw: mw, cur: cur}
}

// f36Converge runs maintenance passes (placement on, raw recompression off)
// until a pass is idle; it returns the first error a pass reports.
func f36Converge(t *testing.T, s *Store) error {
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait, opt.RecompressRaw = true, time.Minute, false
	for pass := 0; pass < 20; pass++ {
		rep, err := s.maintainOnline(context.Background(), opt)
		if err != nil {
			return err
		}
		p := rep.Placement
		if p == nil {
			return fmt.Errorf("no placement report")
		}
		if e := p.PolicyError + p.RemoteError + p.OffloadError + p.CollectError; e != "" {
			return fmt.Errorf("pass %d: %s", pass, e)
		}
		if rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && (p.Offload == nil || p.Offload.Packs == 0 && p.Offload.PendingPacks == 0) && pass > 0 {
			return nil
		}
	}
	return nil
}

// F36_FIX_SIZE (bytes per key, default 400000) and F36_PART (multipart part
// bytes) let the crash sweep cover multipart uploads.
func f36FixSize() int {
	if v, err := strconv.Atoi(os.Getenv("F36_FIX_SIZE")); err == nil && v > 0 {
		return v
	}
	return 400_000
}

func f36SetPart(t *testing.T) {
	if v, err := strconv.ParseInt(os.Getenv("F36_PART"), 10, 64); err == nil && v > 0 {
		old := remotePartBytes
		remotePartBytes = v
		if t != nil {
			t.Cleanup(func() { remotePartBytes = old })
		}
	}
}

func f36CleanAll(o f36RemoteObject) bool { return o.LivePhysical < o.Size }

type f36RemoteState struct {
	Objects, Bytes int64
	Orphans        int // listed objects no sidecar (live or retired) names
	Unlisted       int // live sidecars whose object is not listed
	Retired        int // retired sidecars still on disk
	Uploads        int // multipart uploads in progress at the endpoint
}

func f36Remote(t *testing.T, fx *f36Fix, s *Store) f36RemoteState {
	page, err := fx.r.store.ListObjectsV2(fx.r.bucket, "", "", "", 100000)
	f36Must(t, err)
	named := map[string]bool{}
	live := map[string]bool{}
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			named[path.Base(b.side.Key)] = true
			live[path.Base(b.side.Key)] = true
		}
	}
	var retired int
	filepath.WalkDir(fx.dir, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if strings.HasSuffix(e.Name(), remoteRetiredSuffix) || strings.HasSuffix(e.Name(), remoteSidecarSuffix) {
			var sc remoteSidecar
			if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &sc) == nil {
				named[path.Base(sc.Key)] = true
				if strings.HasSuffix(e.Name(), remoteRetiredSuffix) {
					retired++
				}
			}
		}
		return nil
	})
	st := f36RemoteState{Retired: retired}
	if up, err := fx.r.store.ListMultipartUploads(fx.r.bucket, "", "", "", "", 1000); err == nil {
		st.Uploads = len(up.uploads)
	}
	listed := map[string]bool{}
	for _, o := range page.contents {
		if strings.Contains(o.key, "/meta/") {
			continue
		}
		st.Objects++
		st.Bytes += o.entry.size
		listed[path.Base(o.key)] = true
		if !named[path.Base(o.key)] {
			st.Orphans++
		}
	}
	for k := range live {
		if !listed[k] {
			st.Unlisted++
		}
	}
	return st
}

// f36Check reads every key byte-exact and runs a deep verify.
func f36Check(t *testing.T, fx *f36Fix, s *Store) error {
	for _, k := range slices.Sorted(maps.Keys(fx.cur)) {
		got, err := df31Read(s, k)
		if err != nil {
			return fmt.Errorf("%s: %v", k, err)
		}
		if sha256.Sum256(got) != sha256.Sum256(fx.cur[k]) {
			return fmt.Errorf("%s: content hash differs", k)
		}
	}
	res, err := s.Verify(true)
	if err != nil {
		return err
	}
	if !res.OK() {
		b, _ := json.Marshal(res.Issues)
		return fmt.Errorf("deep verify: %s", b)
	}
	return nil
}

func f36Emit(t *testing.T, v any) {
	b, _ := json.Marshal(v)
	t.Logf("F36RESULT %s", b)
	if p := os.Getenv("F36_FAULT_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
}

// isNew reports whether a request names a pack object absent at fixture end.
type f36Known map[string]bool

func f36Snapshot(t *testing.T, fx *f36Fix) f36Known {
	page, err := fx.r.store.ListObjectsV2(fx.r.bucket, "", "", "", 100000)
	f36Must(t, err)
	k := f36Known{}
	for _, o := range page.contents {
		k[path.Base(o.key)] = true
	}
	return k
}

func f36IsPack(r *http.Request) bool {
	return strings.Contains(r.URL.Path, "/packs/") || strings.Contains(r.URL.Path, "/bundles/")
}

// TestF36Fault injects one endpoint fault into the cleaning passes of the
// fixture, then removes it and lets fault-free passes run.
func TestF36Fault(t *testing.T) {
	type scenario struct {
		name string
		hook func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool
	}
	newObj := func(known f36Known, r *http.Request) bool {
		return f36IsPack(r) && !known[path.Base(r.URL.Path)]
	}
	scenarios := []scenario{
		{"put-fails-500", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if (r.Method == http.MethodPut || r.Method == http.MethodPost) && newObj(known, r) {
					fired.Add(1)
					http.Error(w, "injected", 500)
					return true
				}
				return false
			}
		}},
		{"put-acked-not-stored", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodPut && newObj(known, r) && r.URL.Query().Get("partNumber") == "" {
					fired.Add(1)
					io.Copy(io.Discard, r.Body)
					w.Header().Set("ETag", `"00000000000000000000000000000000"`)
					w.WriteHeader(200)
					return true
				}
				return false
			}
		}},
		{"readback-corrupt", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodGet && newObj(known, r) {
					fired.Add(1)
					f36Rewrite(w, r, fx, func(b []byte) []byte {
						if len(b) > 0 {
							b[len(b)/2] ^= 0x40
						}
						return b
					})
					return true
				}
				return false
			}
		}},
		{"new-object-invisible-2", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			seen := map[string]int{}
			var mu sync.Mutex
			return func(w http.ResponseWriter, r *http.Request) bool {
				if (r.Method == http.MethodGet || r.Method == http.MethodHead) && newObj(known, r) {
					mu.Lock()
					seen[r.URL.Path]++
					n := seen[r.URL.Path]
					mu.Unlock()
					if n <= 2 {
						fired.Add(1)
						w.Header().Set("Content-Type", "application/xml")
						w.WriteHeader(404)
						if r.Method == http.MethodGet {
							io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code><Message>injected</Message></Error>`)
						}
						return true
					}
				}
				return false
			}
		}},
		{"delete-fails-500", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodDelete || (r.Method == http.MethodPost && r.URL.Query().Has("delete")) {
					fired.Add(1)
					http.Error(w, "injected", 500)
					return true
				}
				return false
			}
		}},
		{"list-omits-everything", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodGet && !strings.Contains(strings.TrimPrefix(r.URL.Path, "/"), "/") {
					fired.Add(1)
					w.Header().Set("Content-Type", "application/xml")
					io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>remote-packs</Name><KeyCount>0</KeyCount><IsTruncated>false</IsTruncated></ListBucketResult>`)
					return true
				}
				return false
			}
		}},
		{"list-phantom-entry", func(fx *f36Fix, known f36Known, fired *atomic.Int64) func(http.ResponseWriter, *http.Request) bool {
			return func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodGet && !strings.Contains(strings.TrimPrefix(r.URL.Path, "/"), "/") {
					fired.Add(1)
					f36Rewrite(w, r, fx, func(b []byte) []byte {
						i := bytes.Index(b, []byte("<Key>"))
						j := bytes.Index(b, []byte("/packs/"))
						if i < 0 || j < 0 {
							return b
						}
						key := string(b[i+5:j]) + "/packs/00000000000000000000000000000f36.pack"
						ph := `<Contents><Key>` + key + `</Key><LastModified>2020-01-01T00:00:00.000Z</LastModified><ETag>"f36"</ETag><Size>123</Size><StorageClass>STANDARD</StorageClass></Contents>`
						return bytes.Replace(b, []byte("</ListBucketResult>"), []byte(ph+"</ListBucketResult>"), 1)
					})
					return true
				}
				return false
			}
		}},
	}
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			mw := &f36MW{}
			fx := f36FaultFixture(t, mw)
			known := f36Snapshot(t, fx)
			s, err := openStoreWith(fx.dir, true, true, true)
			f36Must(t, err)
			defer func() { s.Close() }()
			before := f36Remote(t, fx, s)
			f36RemotePolicy = f36CleanAll
			oldGrace := remoteGrace
			remoteGrace = 0 // collect in the same passes, so DELETE and LIST faults bite
			defer func() { remoteGrace = oldGrace }()
			var fired atomic.Int64
			mw.Hook = sc.hook(fx, known, &fired)
			b0 := mw.C.snap()
			ferr := f36Converge(t, s)
			during := f36Remote(t, fx, s)
			cerr := f36Check(t, fx, s)
			mw.Hook = nil
			rerr := f36Converge(t, s)
			after := f36Remote(t, fx, s)
			_, xerr := s.remoteCollect(0, true) // an explicit collect: what a later scheduled one reclaims
			afterCollect := f36Remote(t, fx, s)
			aerr := f36Check(t, fx, s)
			d := mw.C.snap().sub(b0)
			res := map[string]any{"test": "fault", "scenario": sc.name, "fired": fired.Load(), "pass_error": errS(ferr),
				"check_under_fault": errS(cerr), "recovery_error": errS(rerr), "check_after": errS(aerr),
				"before": before, "under_fault": during, "after": after, "after_collect": afterCollect, "collect_error": errS(xerr), "puts": d.Puts, "gets": d.Gets, "deletes": d.Deletes, "lists": d.Lists}
			f36Emit(t, res)
			if cerr != nil || aerr != nil || rerr != nil {
				t.Errorf("%s: content or recovery failed: %v / %v / %v", sc.name, cerr, rerr, aerr)
			}
			if afterCollect.Orphans != 0 || xerr != nil {
				t.Errorf("%s: orphans after an explicit collect: %+v %v", sc.name, afterCollect, xerr)
			}
			if after.Unlisted != 0 || during.Unlisted != 0 {
				t.Errorf("%s: a live sidecar names an object that is not listed", sc.name)
			}
		})
	}
}

func errS(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

// TestF36Crash kills a child process that runs the cleaning passes at the
// k-th request (any method) to the endpoint, either before
// the request is applied or right after it is applied (the client never sees
// the answer), for every k of a fault-free run; then recovers in this
// process and checks content, verify, orphans and reclaim.
func TestF36Crash(t *testing.T) {
	if os.Getenv("F36_CHILD_DIR") != "" {
		t.Skip("child")
	}
	run := func(fx *f36Fix, killAt int64, after bool) (int64, string, error) {
		var n atomic.Int64
		var cmd *exec.Cmd
		var killed atomic.Bool
		var what atomic.Value
		what.Store("")
		fx.mw.Hook = func(w http.ResponseWriter, r *http.Request) bool {
			if killed.Load() {
				http.Error(w, "dead", 503)
				return true
			}
			k := n.Add(1)
			if killed.Load() {
				http.Error(w, "dead", 503)
				return true
			}
			if killAt > 0 && k == killAt {
				what.Store(r.Method + " " + f36Kind(r) + " " + r.URL.RawQuery)
				if after {
					rec := httptest.NewRecorder()
					f36Inner(fx).ServeHTTP(rec, r)
				}
				killed.Store(true)
				cmd.Process.Signal(syscall.SIGKILL)
				http.Error(w, "dead", 503)
				return true
			}
			return false
		}
		defer func() { fx.mw.Hook = nil }()
		cmd = exec.Command(os.Args[0], "-test.run", "^TestF36CrashChild$", "-test.v")
		cmd.Env = append(os.Environ(), "F36_CHILD_DIR="+fx.dir)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		f36Must(t, cmd.Start())
		err := cmd.Wait()
		if killAt == 0 && err != nil {
			t.Fatalf("child: %v\n%s", err, out.String())
		}
		return n.Load(), what.Load().(string), err
	}
	f36SetPart(t)
	// fault-free count of requests
	mw := &f36MW{}
	fx := f36FaultFixture(t, mw)
	total, _, _ := run(fx, 0, false)
	t.Logf("fault-free cleaning: %d requests", total)
	if total == 0 {
		t.Fatal("no cleaning happened")
	}
	for _, after := range []bool{false, true} {
		for k := int64(1); k <= total; k++ {
			mw := &f36MW{}
			fx := f36FaultFixture(t, mw)
			s0, err := openStoreWith(fx.dir, true, true, true)
			f36Must(t, err)
			base := f36Remote(t, fx, s0)
			f36Must(t, s0.Close())
			closeRemoteStore(fx.dir)
			_, what, cerr := run(fx, k, after)
			s, err := openStoreWith(fx.dir, true, true, true)
			if err != nil {
				f36Emit(t, map[string]any{"test": "crash", "k": k, "after": after, "what": what, "reopen_error": err.Error()})
				t.Errorf("k=%d after=%v: reopen: %v", k, after, err)
				continue
			}
			atCrash := f36Remote(t, fx, s)
			e1 := f36Check(t, fx, s)
			f36RemotePolicy = f36CleanAll
			oldGrace := remoteGrace
			remoteGrace = 0
			rerr := f36Converge(t, s)
			remoteGrace = oldGrace
			f36RemotePolicy = nil
			fin := f36Remote(t, fx, s)
			e2 := f36Check(t, fx, s)
			s.Close()
			closeRemoteStore(fx.dir)
			f36Emit(t, map[string]any{"test": "crash", "k": k, "of": total, "after": after, "what": what, "child_exit": errS(cerr),
				"base": base, "at_crash": atCrash, "check_after_restart": errS(e1), "recovery_error": errS(rerr), "final": fin, "check_final": errS(e2)})
			if e1 != nil || e2 != nil || rerr != nil || fin.Orphans != 0 || fin.Unlisted != 0 || atCrash.Unlisted != 0 || fin.Uploads != 0 {
				t.Errorf("k=%d after=%v (%s): restart %v recovery %v final %v state %+v", k, after, what, e1, rerr, e2, fin)
			}
		}
	}
}

func f36Kind(r *http.Request) string {
	p := r.URL.Path
	switch {
	case strings.Contains(p, "/meta/"):
		return "meta"
	case f36IsPack(r) && r.URL.Query().Has("uploadId"):
		return "pack-multipart"
	case f36IsPack(r):
		return "pack"
	case r.URL.Query().Has("delete"):
		return "multi-delete"
	}
	return path.Base(p)
}

// f36Inner is the endpoint without the middleware (applies a request whose
// answer the killed client never reads).
func f36Inner(fx *f36Fix) http.Handler {
	return NewServer(fx.r.store, Credentials{AccessKeyID: "AKIAF36LABREMOTEACCS1", SecretAccessKey: "F36LabRemoteSecretKeyForZeroS3Tests01234"}, "us-east-1")
}

// TestF36CrashChild runs the cleaning passes of a crash scenario; the parent
// kills it.
func TestF36CrashChild(t *testing.T) {
	dir := os.Getenv("F36_CHILD_DIR")
	if dir == "" {
		t.Skip("parent")
	}
	f36RemotePolicy = f36CleanAll
	remoteGrace = 0
	f36SetPart(nil)
	s, err := openStoreWith(dir, true, true, true)
	f36Must(t, err)
	f36Must(t, f36Converge(t, s))
	f36Must(t, s.Close())
}

// TestF36Reader: a reader opens a key, reads its first chunk, and pauses
// while the object holding it is rewritten, retired and collected with the
// given grace; then it reads on. Concurrent readers also loop over all keys
// during the passes.
func TestF36Reader(t *testing.T) {
	for _, grace := range []time.Duration{0, 15 * time.Minute} {
		t.Run(strconv.Itoa(int(grace.Minutes()))+"m", func(t *testing.T) {
			mw := &f36MW{}
			fx := f36FaultFixture(t, mw)
			// no prefetch and a tiny page cache: the paused reader's later
			// pages must come from the endpoint after the passes
			oa, om, oc := remoteAheadBytes, remoteMaxGetBytes, remoteCacheBytes
			remoteAheadBytes, remoteMaxGetBytes, remoteCacheBytes = 0, remotePageBytes, 4*remotePageBytes
			defer func() { remoteAheadBytes, remoteMaxGetBytes, remoteCacheBytes = oa, om, oc }()
			s, err := openStoreWith(fx.dir, true, true, true)
			f36Must(t, err)
			defer func() { s.Close() }()
			// a key in a partially dead object: k3 (first burst, never rewritten)
			key := "k03"
			want := fx.cur[key]
			entry, sm, err := s.headServed("b", key)
			f36Must(t, err)
			rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
			first, err := rd.next()
			f36Must(t, err)
			stop := make(chan struct{})
			var bad atomic.Int64
			var reads atomic.Int64
			var wg sync.WaitGroup
			var errs sync.Map
			for g := range 3 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for {
						select {
						case <-stop:
							return
						default:
						}
						for _, k := range slices.Sorted(maps.Keys(fx.cur)) {
							got, err := df31Read(s, k)
							reads.Add(1)
							if err != nil || !bytes.Equal(got, fx.cur[k]) {
								bad.Add(1)
								errs.Store(fmt.Sprintf("%d:%s", g, k), errS(err))
							}
						}
					}
				}()
			}
			f36RemotePolicy = f36CleanAll
			oldGrace := remoteGrace
			remoteGrace = grace
			cerr := f36Converge(t, s)
			// the collect in the passes ran with this grace; run one more explicitly
			crep, collErr := s.remoteCollect(grace, true)
			remoteGrace = oldGrace
			close(stop)
			wg.Wait()
			g0 := mw.C.snap()
			got := append([]byte(nil), first...)
			var rerr error
			for {
				d, err := rd.next()
				if err == io.EOF {
					break
				}
				if err != nil {
					rerr = err
					break
				}
				got = append(got, d...)
			}
			rd.close()
			rest := mw.C.snap().sub(g0)
			paused := "ok"
			if rerr != nil {
				paused = "error: " + errS(rerr)
			} else if !bytes.Equal(got, want) {
				paused = "WRONG BYTES"
			}
			var es []string
			errs.Range(func(k, v any) bool { es = append(es, k.(string)+"="+v.(string)); return len(es) < 5 })
			st := f36Remote(t, fx, s)
			f36Emit(t, map[string]any{"test": "reader", "grace_min": grace.Minutes(), "pass_error": errS(cerr), "collect_error": errS(collErr),
				"collected": len(crep.Deleted), "paused_reader": paused, "first_chunk": len(first), "rest_gets": rest.Gets, "deletes_total": mw.C.Deletes.Load(), "concurrent_reads": reads.Load(), "concurrent_bad": bad.Load(), "errors": es, "remote": st,
				"check": errS(f36Check(t, fx, s))})
			if paused == "WRONG BYTES" || bad.Load() > 0 {
				t.Errorf("grace %v: paused %s, concurrent bad %d %v", grace, paused, bad.Load(), es)
			}
		})
	}
}

// TestF36Damage removes or damages a live remote object behind the engine's
// back and records what a read and a deep verify report: an error is the
// required outcome, never wrong bytes.
func TestF36Damage(t *testing.T) {
	for _, kind := range []string{"missing", "flip-same-size", "flip-every-64k", "truncated"} {
		t.Run(kind, func(t *testing.T) {
			mw := &f36MW{}
			fx := f36FaultFixture(t, mw)
			s, err := openStoreWith(fx.dir, true, true, true)
			f36Must(t, err)
			defer func() { s.Close() }()
			// the object holding k03
			var victim string
			for _, p := range s.packSnap().packs {
				if b := remoteBodyAt(p.path); b != nil {
					victim = b.side.Key
					break
				}
			}
			page, err := fx.r.store.ListObjectsV2(fx.r.bucket, "", "", "", 100000)
			f36Must(t, err)
			var full string
			for _, o := range page.contents {
				if path.Base(o.key) == path.Base(victim) {
					full = o.key
				}
			}
			if full == "" {
				t.Fatal("victim not listed")
			}
			var body []byte
			if kind != "missing" {
				e, sm, err := fx.r.store.headServed(fx.r.bucket, full)
				f36Must(t, err)
				rd := fx.r.store.openServedReader(sm, byteRange{0, e.size - 1})
				for {
					d, err := rd.next()
					if err == io.EOF {
						break
					}
					f36Must(t, err)
					body = append(body, d...)
				}
				rd.close()
			}
			switch kind {
			case "missing":
				f36Must(t, fx.r.store.DeleteObject(fx.r.bucket, full))
			case "flip-same-size":
				body[len(body)/2] ^= 0x40
				_, err := fx.r.store.PutObject(fx.r.bucket, full, body, "application/octet-stream", nil)
				f36Must(t, err)
			case "flip-every-64k":
				for i := 1000; i < len(body); i += 64 << 10 {
					body[i] ^= 0x40
				}
				_, err := fx.r.store.PutObject(fx.r.bucket, full, body, "application/octet-stream", nil)
				f36Must(t, err)
			case "truncated":
				_, err := fx.r.store.PutObject(fx.r.bucket, full, body[:len(body)/2], "application/octet-stream", nil)
				f36Must(t, err)
			}
			closeRemoteStore(fx.dir)
			s.Close()
			s, err = openStoreWith(fx.dir, true, true, true)
			f36Must(t, err)
			wrong, failed, ok := 0, 0, 0
			for _, k := range slices.Sorted(maps.Keys(fx.cur)) {
				got, err := df31Read(s, k)
				switch {
				case err != nil:
					failed++
				case !bytes.Equal(got, fx.cur[k]):
					wrong++
				default:
					ok++
				}
			}
			res, verr := s.Verify(true)
			issues := len(res.Issues)
			f36Emit(t, map[string]any{"test": "damage", "kind": kind, "reads_ok": ok, "reads_failed": failed, "reads_wrong": wrong,
				"verify_error": errS(verr), "verify_issues": issues})
			if wrong > 0 {
				t.Errorf("%s: %d reads returned wrong bytes", kind, wrong)
			}
			if failed == 0 && kind != "flip-same-size" {
				t.Errorf("%s: no read failed", kind)
			}
		})
	}
}

// f36Rewrite serves r from the endpoint into a buffer, lets mutate change the
// body, and writes the result (status and headers kept, length fixed).
func f36Rewrite(w http.ResponseWriter, r *http.Request, fx *f36Fix, mutate func([]byte) []byte) {
	rec := httptest.NewRecorder()
	f36Inner(fx).ServeHTTP(rec, r)
	b := mutate(rec.Body.Bytes())
	for k, v := range rec.Header() {
		w.Header()[k] = v
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(rec.Code)
	w.Write(b)
}
