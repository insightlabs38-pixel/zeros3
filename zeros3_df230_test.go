package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---- a source and a follower, each a server on loopback (section 16zl3) ----

type df230Side struct {
	t   *testing.T
	dir string
	s   *Store
	l   *df203Lab
	ts  *httptest.Server
	cfg syncClientConfig
	h   atomic.Pointer[http.Handler]
}

func df230Open(t *testing.T, dir string) *df230Side {
	t.Helper()
	x := &df230Side{t: t, dir: dir}
	x.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { (*x.h.Load()).ServeHTTP(w, r) }))
	x.open()
	t.Cleanup(func() { x.ts.Close(); x.s.Close() })
	sg := x.l.signer
	x.cfg = syncClientConfig{Endpoint: x.ts.URL, Region: sg.region, Creds: Credentials{AccessKeyID: sg.accessKey, SecretAccessKey: sg.secretKey}}
	return x
}

func (x *df230Side) open() {
	s, err := OpenStore(x.dir)
	mustOK(x.t, err)
	x.s, x.l = s, newDF203Lab(x.t, s)
	h := x.l.h
	x.h.Store(&h)
}

func (x *df230Side) reopen() {
	mustOK(x.t, x.s.Close())
	x.open()
}

func df230Run(t *testing.T, src, dst *df230Side, bucket string, limit int) FollowReport {
	t.Helper()
	rep, err := followRun(context.Background(), followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: bucket, Limit: limit})
	if err != nil {
		t.Fatalf("follow %s: %v (%+v)", bucket, err, rep)
	}
	return rep
}

// df230Same checks that the follower holds what the source holds: digests of the scope with settings at one generation,
// what S3 clients list, and the bytes of every version.
func df230Same(t *testing.T, what string, src, dst *df230Side, bucket string) uint64 {
	t.Helper()
	a, err := src.s.FollowDigestOf(bucket)
	mustOK(t, err)
	b, err := dst.s.FollowDigestOf(bucket)
	mustOK(t, err)
	if !b.Follower || b.Unsettled || b.Store != a.Store || b.Generation != a.Generation || !a.same(b) {
		t.Fatalf("%s: source %+v, follower %+v", what, a, b)
	}
	la, lb := src.l.list(bucket), dst.l.list(bucket)
	if !slices.Equal(la, lb) {
		t.Fatalf("%s: versions at the source %q, at the follower %q", what, la, lb)
	}
	for _, line := range la {
		f := strings.Fields(line)
		if f[2] == "true" { // a marker
			continue
		}
		q := "/" + bucket + "/" + f[0]
		if f[1] != "null" {
			q += "?versionId=" + f[1]
		} else if f[3] != "true" {
			continue
		}
		x, y := src.l.want(200, "GET", q, ""), dst.l.want(200, "GET", q, "")
		if !bytes.Equal(x.Body.Bytes(), y.Body.Bytes()) || x.Header().Get("ETag") != y.Header().Get("ETag") {
			t.Fatalf("%s: %s differs", what, q)
		}
		if g := y.Header().Get(followGenHeader); g != strconv.FormatUint(b.Generation, 10) {
			t.Fatalf("%s: %s read at generation %q, the follower is at %d", what, q, g, b.Generation)
		}
	}
	return b.Generation
}

// df230Ops changes the source's buckets p and v in every way the feed names: puts, overwrites, deletes, markers,
// deletes by version, transactions, uploads, rules and their passes, prunes.
type df230Ops struct {
	t   *testing.T
	src *df230Side
	rng *rand.Rand
	ids []string
}

func (o *df230Ops) put(bucket, key string) {
	body := strings.Repeat(fmt.Sprintf("%s/%s %d ", bucket, key, o.rng.Uint64()), 1+o.rng.IntN(300))
	w := o.src.l.want(200, "PUT", "/"+bucket+"/"+key, body)
	if id := w.Header().Get("x-amz-version-id"); id != "" {
		o.ids = append(o.ids, id)
	}
}

func (o *df230Ops) step() {
	t, l, rng := o.t, o.src.l, o.rng
	keys := []string{"a", "b", "c", "d/1", "d/2", "e"}
	key := func() string { return keys[rng.IntN(len(keys))] }
	switch k := rng.IntN(16); {
	case k < 4:
		o.put("p", key())
	case k < 8:
		o.put("v", key())
	case k == 8:
		l.do("DELETE", "/p/"+key(), "")
	case k == 9:
		l.do("DELETE", "/v/"+key(), "")
	case k == 10 && len(o.ids) > 0:
		l.do("DELETE", "/v/"+key()+"?versionId="+o.ids[rng.IntN(len(o.ids))], "")
	case k == 11:
		x, y := fmt.Sprint(rng.Uint64()), fmt.Sprint(rng.Uint64())
		if a, b := key(), key(); a != b {
			_, err := o.src.s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://p/" + a, Text: &x}, {Put: "s3://p/" + b, Text: &y}}})
			mustOK(t, err)
		}
	case k == 12:
		k := key()
		w := l.want(200, "POST", "/p/"+k+"?uploads", "")
		id := strings.Split(strings.Split(w.Body.String(), "<UploadId>")[1], "</UploadId>")[0]
		w = l.want(200, "PUT", "/p/"+k+"?partNumber=1&uploadId="+url.QueryEscape(id), fmt.Sprint("part ", rng.Uint64()))
		l.want(200, "POST", "/p/"+k+"?uploadId="+url.QueryEscape(id),
			`<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>`+w.Header().Get("ETag")+`</ETag></Part></CompleteMultipartUpload>`)
	case k == 13:
		rules := []string{df203Rule("<Prefix></Prefix>", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>1</NewerNoncurrentVersions></NoncurrentVersionExpiration>"),
			df203Rule("<Prefix>d/</Prefix>", "<Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>")}
		l.rules("v", rules[:1+rng.IntN(2)]...)
		lc, err := o.src.s.lifecycleOf("v")
		mustOK(t, err)
		_, err = o.src.s.runLifecycle(context.Background(), "v", lc, time.Now().Add(72*time.Hour), false, nil)
		mustOK(t, err)
	case k == 14:
		one := 1
		res, err := o.src.s.PlanHistoryPrune(historyPruneOptions{Bucket: "p", KeepLast: &one})
		mustOK(t, err)
		mustOK(t, o.src.s.ApplyHistoryPrune(&res))
	default:
		_, err := o.src.s.maintainJournalSeal(1)
		mustOK(t, err)
	}
}

func df230Source(t *testing.T, seed uint64) (*df230Side, *df230Ops) {
	src := df230Open(t, t.TempDir())
	for _, b := range []string{"p", "v"} {
		src.l.want(200, "PUT", "/"+b, "")
	}
	src.l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	return src, &df230Ops{t: t, src: src, rng: rand.New(rand.NewPCG(230, seed))}
}

// A follower of each bucket, brought forward between random changes of every kind, page sizes of any length, folds of the
// source's history (a resync), and restarts of the follower: always what the source is, with its IDs and settings.
func TestDF230Model(t *testing.T) {
	for seed := range uint64(3) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			df144Small(t, 2<<20)
			src, ops := df230Source(t, seed)
			dst := df230Open(t, t.TempDir())
			resyncs := 0
			for step := range 160 {
				ops.step()
				if step%9 != 8 {
					continue
				}
				if step%27 == 26 {
					dst.reopen()
				}
				for _, b := range []string{"p", "v"} {
					rep := df230Run(t, src, dst, b, 1+ops.rng.IntN(5))
					resyncs += rep.Resyncs
					df230Same(t, fmt.Sprintf("step %d, %s", step, b), src, dst, b)
				}
			}
			if resyncs < 2 {
				t.Fatalf("%d resyncs: only the first state was taken", resyncs)
			}
			// What a follower refuses, and what it does not do itself.
			dst.l.want(403, "PUT", "/v/new", "x")
			dst.l.want(403, "DELETE", "/p/a", "")
			dst.l.want(403, "PUT", "/v?lifecycle", df203XML(df203Rule("<Prefix></Prefix>", "<Expiration><Days>1</Days></Expiration>")))
			if _, err := dst.s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://p/t", Text: new(string)}}}); !errors.Is(err, errFollowed) {
				t.Fatalf("a transaction into a follower: %v", err)
			}
			one := 1
			if res, err := dst.s.PlanHistoryPrune(historyPruneOptions{Bucket: "v", KeepLast: &one}); err != nil || len(res.Versions) > 0 && !errors.Is(dst.s.ApplyHistoryPrune(&res), errFollowed) {
				t.Fatalf("a prune of a follower's versions: %v", err)
			}
			if lc := dst.s.lifecycles(); len(lc) != 0 {
				t.Fatalf("the follower would carry out rules itself: %v", lc)
			}
			if src.s.lifecycles()["v"] == nil {
				t.Fatal("the source has no rules: the model did not reach them")
			}
		})
	}
}

// Reads at a follower: the generation on every answer, a minimum waited for or refused, staleness, views that are one
// generation, a source that is gone, and the end of following.
func TestDF230Reads(t *testing.T) {
	src, ops := df230Source(t, 9)
	dst := df230Open(t, t.TempDir())
	for range 20 {
		ops.put("v", "k")
	}
	df230Run(t, src, dst, "v", 0)
	g := df230Same(t, "first", src, dst, "v")
	f, err := dst.s.FollowShow("v")
	mustOK(t, err)
	if f.Confirmed == nil || f.Resyncs != 0 || f.Commits != 0 {
		t.Fatalf("a state and a page that reaches the source's head: %+v", f)
	}
	// Staleness is measured from that confirmation.
	time.Sleep(1100 * time.Millisecond)
	dst.l.want(503, "GET", "/v/k", "", followStaleHeader, "1")
	if w := dst.l.want(200, "GET", "/v/k", "", followStaleHeader, "60"); w.Header().Get(followAgeHeader) == "" {
		t.Fatal("no confirmed age")
	}
	df230Run(t, src, dst, "v", 0)
	dst.l.want(200, "GET", "/v/k", "", followStaleHeader, "1")
	// A minimum beyond the follower: refused at once without a wait; with one, answered once it is there.
	w := dst.l.want(503, "GET", "/v/k", "", followMinHeader, fmt.Sprint(g+1), followWaitHeader, "0")
	if !strings.Contains(w.Body.String(), "GenerationUnavailable") || w.Header().Get(followGenHeader) != fmt.Sprint(g) {
		t.Fatalf("refusal: %s %v", w.Body, w.Header())
	}
	ops.put("v", "k")
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- dst.l.do("GET", "/v/k", "", followMinHeader, fmt.Sprint(g+1), followWaitHeader, "20") }()
	time.Sleep(50 * time.Millisecond)
	df230Run(t, src, dst, "v", 0)
	if w := <-done; w.Code != 200 || w.Body.String() != src.l.want(200, "GET", "/v/k", "").Body.String() {
		t.Fatalf("waited read: %d", w.Code)
	}
	g = df230Same(t, "second", src, dst, "v")
	// A view is a generation: the one named, or none.
	view := func(gen uint64) *httptest.ResponseRecorder {
		m := ViewMember{Name: "v", Kind: "snapshot", Bucket: "v", FollowGeneration: gen}
		b, _ := json.Marshal(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{m}})
		return dst.l.do("POST", zeros3ViewPath, string(b))
	}
	w = view(0)
	var vr ViewResult
	if json.Unmarshal(w.Body.Bytes(), &vr); w.Code != 200 || vr.Members[0].FollowGeneration != g || vr.Members[0].FollowStore == "" {
		t.Fatalf("view: %d %s", w.Code, w.Body)
	}
	before := dst.l.want(200, "GET", "/"+vr.Bucket+"/v/k", "").Body.String()
	ops.put("v", "k")
	df230Run(t, src, dst, "v", 0)
	if after := dst.l.want(200, "GET", "/"+vr.Bucket+"/v/k", "").Body.String(); after != before {
		t.Fatal("the view moved with the follower")
	}
	if w := view(g); w.Code != 503 || !strings.Contains(w.Body.String(), "GenerationUnavailable") {
		t.Fatalf("a view of a generation the follower left: %d %s", w.Code, w.Body)
	}
	// The source is gone: the follower answers at what it has, never claims more, and latest is refused.
	g = df230Same(t, "third", src, dst, "v")
	src.ts.Close()
	c := followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v"}
	t0 := time.Now()
	if _, err := followRun(context.Background(), c); err == nil {
		t.Fatal("a run without its source")
	}
	var out bytes.Buffer
	if _, err := followGet(context.Background(), c, "k", "latest", &out); !errors.Is(err, errFollowBehind) {
		t.Fatalf("latest without the source: %v", err)
	}
	rd, err := followGet(context.Background(), c, "k", "stale:1h", &out)
	if err != nil || rd.Route != "follower" || rd.Generation != g {
		t.Fatalf("stale read: %+v %v", rd, err)
	}
	if rd, err := followGet(context.Background(), c, "k", fmt.Sprintf("min:%d", g+1), &out); err == nil {
		t.Fatalf("a minimum the follower lacks, with no source: %+v", rd)
	}
	t.Logf("without the source: %v", time.Since(t0))
	// Stopped: an ordinary bucket.
	mustOK(t, dst.s.FollowStop("v"))
	dst.l.want(200, "PUT", "/v/k", "mine")
	if dst.s.lifecycles() == nil {
		t.Fatal("unreachable")
	}
	dst.reopen()
	if dst.s.followOf("v") != nil {
		t.Fatal("following came back after a restart")
	}
}

// A follower cut off while it applies (a crash of its process, at any of three moments) is at its old generation or between
// it and the next: views and checks refuse it, plain reads say the old generation, and the next run applies what is missing
// once, with no change applied twice.
func TestDF230Interrupt(t *testing.T) {
	for _, point := range []string{hookFollowApplying, hookFollowGroup, hookFollowApplied} {
		t.Run(point, func(t *testing.T) {
			src, ops := df230Source(t, 4)
			dst := df230Open(t, t.TempDir())
			for range 30 {
				ops.step()
			}
			df230Run(t, src, dst, "v", 0)
			old := df230Same(t, "before", src, dst, "v")
			for range 40 {
				ops.put("v", fmt.Sprintf("k%d", ops.rng.IntN(5)))
				if ops.rng.IntN(4) == 0 {
					ops.src.l.do("DELETE", "/v/k1", "")
				}
			}
			fired := 0
			testHook = func(p string) {
				if p == point {
					if fired++; fired == 2 || point != hookFollowGroup {
						panic("crash")
					}
				}
			}
			_, err := followRun(context.Background(), followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v", Limit: 7})
			testHook = nil
			if err == nil || fired == 0 {
				t.Fatalf("no crash (%d): %v", fired, err)
			}
			dst.reopen()
			f, err := dst.s.FollowShow("v")
			mustOK(t, err)
			if f.Applying <= f.Generation || f.Generation < old || f.From == "" {
				t.Fatalf("after the crash: %+v", f)
			}
			if w := dst.l.want(200, "GET", "/v?versions", ""); w.Header().Get(followGenHeader) != fmt.Sprint(f.Generation) {
				t.Fatalf("a plain read says %q", w.Header().Get(followGenHeader))
			}
			b, _ := json.Marshal(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "v", Kind: "snapshot", Bucket: "v"}}})
			if w := dst.l.do("POST", zeros3ViewPath, string(b)); w.Code != 503 {
				t.Fatalf("a view between generations: %d %s", w.Code, w.Body)
			}
			rep, err := followRun(context.Background(), followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v", Limit: 3, Log: t.Logf})
			mustOK(t, err)
			if rep.Resyncs != 0 {
				t.Fatalf("resynced: %+v", rep)
			}
			df230Same(t, "after", src, dst, "v")
		})
	}
}

// Readers that need the writes the source acknowledged (the source's head as the minimum) get them, or newer, while the
// source goes on writing and a follower follows; never older.
func TestDF230ReadIndex(t *testing.T) {
	src, _ := df230Source(t, 1)
	dst := df230Open(t, t.TempDir())
	src.l.want(200, "PUT", "/v/k", "0")
	df230Run(t, src, dst, "v", 0)
	ctx, stop := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := followRun(ctx, followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v", Follow: true, Wait: time.Second})
		if err != nil && ctx.Err() == nil {
			t.Error(err)
		}
	}()
	var reads, waited atomic.Int64
	for i := 1; i <= 60; i++ {
		src.l.want(200, "PUT", "/v/k", fmt.Sprint(i))
		st, err := src.s.ChangesStatus()
		mustOK(t, err)
		w := dst.l.do("GET", "/v/k", "", followMinHeader, fmt.Sprint(st.Head), followWaitHeader, "20")
		if w.Code != 200 {
			t.Fatalf("read %d: %d %s", i, w.Code, w.Body)
		}
		n, _ := strconv.Atoi(w.Body.String())
		g, _ := strconv.ParseUint(w.Header().Get(followGenHeader), 10, 64)
		if n < i || g < st.Head {
			t.Fatalf("read %d: value %d at generation %d, needed %d", i, n, g, st.Head)
		}
		reads.Add(1)
		if g > st.Head {
			waited.Add(1)
		}
	}
	stop()
	wg.Wait()
	t.Logf("%d reads", reads.Load())
}

// A source that moves (a handoff keeps its store ID and journal) is followed on at its new address from the same cursor.
func TestDF230Moved(t *testing.T) {
	src, ops := df230Source(t, 7)
	dst := df230Open(t, t.TempDir())
	for range 25 {
		ops.step()
	}
	df230Run(t, src, dst, "v", 0)
	df230Same(t, "before", src, dst, "v")
	mustOK(t, src.s.Close())
	moved := filepath.Join(t.TempDir(), "moved")
	mustOK(t, os.CopyFS(moved, os.DirFS(src.dir)))
	os.Remove(filepath.Join(moved, "LOCK"))
	next := df230Open(t, moved)
	src.s, _ = OpenStore(t.TempDir()) // the old one is done; the cleanup closes this
	ops.src = next
	for range 25 {
		ops.step()
	}
	rep := df230Run(t, next, dst, "v", 2)
	if rep.Resyncs != 0 || rep.Commits == 0 {
		t.Fatalf("after the move: %+v", rep)
	}
	df230Same(t, "after the move", next, dst, "v")
	f, err := dst.s.FollowShow("v")
	mustOK(t, err)
	if f.Source != next.cfg.Endpoint {
		t.Fatalf("source %q", f.Source)
	}
	// A check at one generation, recorded.
	c, err := followCheck(context.Background(), followConfig{Source: next.cfg, Dest: dst.cfg, Bucket: "v"})
	if err != nil || !c.Same {
		t.Fatalf("check: %+v %v", c, err)
	}
	if f, _ := dst.s.FollowShow("v"); f.Check == nil || !f.Check.Same || f.Check.Generation != f.Generation {
		t.Fatalf("record: %+v", f.Check)
	}
}

// A bucket's versioning and rules travel with its history (section 15n2) into a running server (16zr), as with a follower's
// state; a history without them (an archive's) leaves the bucket's as they are; a prefix carries none.
func TestDF230Settings(t *testing.T) {
	src, ops := df230Source(t, 3)
	for range 30 {
		ops.step()
	}
	src.l.rules("v", df203Rule("<Prefix>d/</Prefix>", "<Expiration><Days>3</Days></Expiration>"))
	x, _, _, err := src.s.followState("v")
	mustOK(t, err)
	body, err := encodeHistory(x)
	mustOK(t, err)
	y, err := decodeHistory(body)
	mustOK(t, err)
	if y.versioning != versioningEnabled || y.lifecycle == nil || *y.lifecycle == "" || y.state != x.state {
		t.Fatalf("decoded: %q %v", y.versioning, y.lifecycle)
	}
	dst := df230Open(t, t.TempDir())
	cfg := rootTransferConfig{Source: src.cfg, Dest: dst.cfg}
	fc := &followClient{c: followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v"}, rt: cfg}
	fc.sd, _ = discoverZeroS3Sync(src.cfg)
	fc.dd, _ = discoverZeroS3Sync(dst.cfg)
	o, err := dst.s.HistoryImport(context.Background(), y, true)
	mustOK(t, err)
	var refs []FollowRef
	for _, id := range o.Manifests {
		for i := range y.rows {
			if e := &y.rows[i].snapshotEntryV1; e.ManifestUUID == id {
				refs = append(refs, FollowRef{e.Key, id, e.ManifestSHA256})
				break
			}
		}
		for i := range y.d.Entries {
			if e := &y.d.Entries[i]; e.ManifestUUID == id {
				refs = append(refs, FollowRef{e.Key, id, e.ManifestSHA256})
				break
			}
		}
	}
	mustOK(t, fc.sendRefs(followUnique(refs)))
	o, err = dst.s.HistoryImport(context.Background(), y, false)
	if err != nil || !o.Scope.Exact {
		t.Fatalf("import: %+v %v", o, err)
	}
	if !dst.s.keepsVersions("v") || dst.s.lifecycles()["v"].record() != *y.lifecycle {
		t.Fatal("the settings did not come with the history")
	}
	d1, _ := src.s.FollowDigestOf("v")
	d2, _ := dst.s.FollowDigestOf("v")
	if !d1.same(d2) {
		t.Fatalf("%+v %+v", d1, d2)
	}
	// Without settings (as archives write it): the bucket keeps its own.
	y.versioning, y.lifecycle = "", nil
	mustOK(t, dst.s.SetLifecycle("v", nil))
	if _, err := dst.s.HistoryImport(context.Background(), y, false); err != nil || dst.s.lifecycles()["v"] != nil {
		t.Fatalf("a history without rules gave rules: %v", err)
	}
	// A prefix carries no settings, and a history that says otherwise is refused.
	px, err := src.s.scopeNow("v", "d")
	mustOK(t, err)
	pb, err := encodeHistory(px)
	mustOK(t, err)
	if strings.Contains(string(df230Gunzip(t, pb)), "versioning") {
		t.Fatal("a prefix's history names settings")
	}
	px.lifecycle = new(string)
	h := historyHead{px.id, px.bucket, px.prefix, px.bucketCreated, px.state, len(px.rows), len(px.d.Entries), versioningEnabled, nil}
	bad := df230History(t, h, px)
	if _, err := decodeHistory(bad); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("settings of a prefix: %v", err)
	}
}

func df230Gunzip(t *testing.T, b []byte) []byte {
	t.Helper()
	x, err := decodeHistoryText(b)
	mustOK(t, err)
	return x
}

func df230History(t *testing.T, h historyHead, x *scopeState) []byte {
	t.Helper()
	var lines [][]byte
	hb, _ := json.Marshal(h)
	lines = append(lines, hb)
	for i := range x.rows {
		b, _ := json.Marshal(&x.rows[i])
		lines = append(lines, b)
	}
	for i := range x.d.Entries {
		b, _ := json.Marshal(&x.d.Entries[i])
		lines = append(lines, b)
	}
	return gzipLines(t, lines)
}

// Histories with settings decode to what they say, or to an error; never to settings of a prefix.
func FuzzDF230History(f *testing.F) {
	at := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	rules := `{"Rules":[{"Status":"Enabled","Filter":{"Prefix":""},"Expiration":{"Days":3}}]}`
	for _, h := range []historyHead{
		{ID: "11111111-1111-7111-8111-111111111111", Bucket: "v", BucketCreated: &at, Versioning: versioningEnabled, Lifecycle: &rules},
		{ID: "11111111-1111-7111-8111-111111111111", Bucket: "v", Prefix: "d", BucketCreated: &at, Versioning: versioningEnabled},
		{ID: "11111111-1111-7111-8111-111111111111", Bucket: "v", BucketCreated: &at, Versioning: "Suspended"},
	} {
		x := &scopeState{bucket: h.Bucket, prefix: h.Prefix}
		h.State = x.digest()
		b, _ := json.Marshal(h)
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, head []byte) {
		body := gzipLines(t, [][]byte{head})
		x, err := decodeHistory(body)
		if err != nil {
			return
		}
		if (x.versioning != "" || x.lifecycle != nil) && (x.prefix != "" || x.bucketCreated == nil) || x.versioning != "" && x.versioning != versioningEnabled {
			t.Fatalf("decoded %+v", x)
		}
		if x.lifecycle != nil && *x.lifecycle != "" {
			if _, err := parseLifecycleJSON([]byte(*x.lifecycle)); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func gzipLines(t testing.TB, lines [][]byte) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	for _, l := range lines {
		z.Write(append(l, '\n'))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func decodeHistoryText(b []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(z)
}
