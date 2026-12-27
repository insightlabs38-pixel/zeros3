package main

// DF226: consumers of ordered streams (section 16zh2). A consumer's output is the stream's lines, or those it selects,
// each once in its file, across interruptions of any request, concurrent appends, restarts, retention, a copy restored
// on another server and a fallback copy; where history is gone, ahead or different the consumer is told which, and
// nothing it has not taken is written.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df226Cut cancels a consumer's context at its n-th request, and counts requests and response bytes.
type df226Cut struct {
	next   http.RoundTripper
	n, at  atomic.Int64
	bytes  atomic.Int64
	cancel atomic.Pointer[context.CancelFunc]
}

func (c *df226Cut) RoundTrip(r *http.Request) (*http.Response, error) {
	if k := c.n.Add(1); k == c.at.Load() {
		if f := c.cancel.Load(); f != nil {
			(*f)()
		}
	}
	resp, err := c.next.RoundTrip(r)
	if err == nil && resp.ContentLength > 0 {
		c.bytes.Add(resp.ContentLength)
	}
	return resp, err
}

type df226Consumer struct {
	t       *testing.T
	l       *df177Lab
	stream  string
	dir     string
	name    string
	sel     StreamSelect
	hold    time.Duration
	every   int64
	now     func() time.Time
	cut     *df226Cut
	resync  string
	back    *streamClient
	noFile  bool
	outs    [][]byte // with noFile: what each run wrote
	results []StreamConsumed
}

func (l *df177Lab) consumer(stream, name string) *df226Consumer {
	return &df226Consumer{t: l.t, l: l, stream: stream, dir: l.t.TempDir(), name: name, every: 3 << 10, cut: &df226Cut{next: http.DefaultTransport}}
}

func (k *df226Consumer) client() *streamClient {
	c := k.l.client(k.stream)
	c.cfg.HTTPClient = &http.Client{Transport: k.cut}
	c.now = k.now
	return c
}

// run consumes once; stopAt > 0 cancels it at that request.
func (k *df226Consumer) run(stopAt int64) (StreamConsumed, error) {
	k.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	k.cut.n.Store(0)
	k.cut.at.Store(stopAt)
	k.cut.cancel.Store(&cancel)
	cfg := StreamConsume{Consumer: k.name, Receipt: filepath.Join(k.dir, "receipt"), Select: k.sel, Hold: k.hold, Every: k.every, Resync: k.resync, Fallback: k.back}
	var out bytes.Buffer
	if k.noFile {
		cfg.Out = &out
	} else {
		f, err := os.OpenFile(filepath.Join(k.dir, "out"), os.O_RDWR|os.O_CREATE, 0o644)
		mustOK(k.t, err)
		defer f.Close()
		cfg.File = f
	}
	res, err := k.client().consume(ctx, cfg)
	if k.noFile {
		k.outs = append(k.outs, out.Bytes())
	}
	if err == nil {
		k.results = append(k.results, res)
	}
	return res, err
}

func (k *df226Consumer) out() []byte {
	b, err := os.ReadFile(filepath.Join(k.dir, "out"))
	mustOK(k.t, err)
	return b
}

func (k *df226Consumer) receipt() *StreamCursor {
	cur, err := readStreamReceipt(filepath.Join(k.dir, "receipt"))
	mustOK(k.t, err)
	return cur
}

// untilDone runs, cut at a random request, until a run ends cleanly; it returns the number of cut runs.
func (k *df226Consumer) untilDone(rnd *rand.Rand) int {
	k.t.Helper()
	cuts := 0
	for {
		at := int64(1 + rnd.Intn(12))
		if cuts >= 24 {
			at = 0 // enough: the rest in one run
		}
		_, err := k.run(at)
		if err == nil {
			return cuts
		}
		if !errors.Is(err, context.Canceled) && !strings.Contains(err.Error(), "context canceled") {
			k.t.Fatalf("run %d: %v", cuts, err)
		}
		cuts++
	}
}

// The file holds each line once, whatever request a run was cut at; each run begins where the receipt says. Selections
// read on with the mark of the record their place is in.
func TestDF226ResumeExact(t *testing.T) {
	l := newDF177Lab(t)
	rnd := rand.New(rand.NewSource(226))
	data := df177Lines(rnd, 5000)
	cfg := df177Config()
	half := len(data)/2 + bytes.IndexByte(data[len(data)/2:], '\n') + 1
	l.add("s", data[:half], cfg)
	p := func(v int64) *int64 { return &v }
	sels := []StreamSelect{{}, {Series: []string{"s1"}}, {From: p(1_000_000), To: p(3_500_000)}, {From: p(2_000_000), Series: []string{"s2", "s3"}}}
	var ks []*df226Consumer
	for i, sel := range sels {
		k := l.consumer("s", fmt.Sprintf("c%d", i))
		k.sel = sel
		ks = append(ks, k)
		if cuts := k.untilDone(rnd); i == 0 && cuts == 0 {
			t.Fatal("no run was cut")
		}
	}
	l.add("s", data[half:], cfg)
	for i, k := range ks {
		k.untilDone(rnd)
		if _, err := k.run(0); err != nil { // nothing new: nothing written, the receipt stays
			t.Fatal(err)
		}
		want := df177Reference(data, sels[i].From, sels[i].To, sels[i].Series)
		if i == 0 {
			want = data // no selection: every line, also those before the first record
		}
		if got := k.out(); !bytes.Equal(got, want) {
			at := 0
			for at < len(got) && at < len(want) && got[at] == want[at] {
				at++
			}
			t.Fatalf("consumer %d: %d bytes, want %d; differ at %d: %q / %q; results %+v", i, len(got), len(want), at, got[max(at-40, 0):min(at+60, len(got))], want[max(at-40, 0):min(at+60, len(want))], k.results)
		}
		cur := k.receipt()
		if cur.Offset != int64(len(data)) || cur.Output != int64(len(want)) || cur.Delivery != "exactly-once-file" {
			t.Fatalf("consumer %d: %+v", i, cur)
		}
		server, _, err := l.client("s").cursorGet(context.Background(), k.name)
		if err != nil || server == nil || server.Offset != cur.Offset || server.Seq != cur.Seq {
			t.Fatalf("the server's receipt: %+v, %v", server, err)
		}
		last := k.results[len(k.results)-1]
		if last.Written != 0 || last.From != int64(len(data)) {
			t.Fatalf("a run with nothing new: %+v", last)
		}
	}
	// At least once to a writer: every run gives the bytes from where its receipt was, and each place is a line's start.
	k := l.consumer("s", "w")
	k.noFile = true
	k.untilDone(rnd)
	for i, out := range k.outs {
		if !bytes.HasPrefix(data[k.results[0].From:], out) && i == len(k.outs)-1 {
			t.Fatalf("run %d wrote what is not the stream", i)
		}
	}
	if res := k.results[0]; !bytes.Equal(k.outs[len(k.outs)-1], data[res.From:]) || res.Cursor.Delivery != "at-least-once" {
		t.Fatalf("%+v", res)
	}
	// A place that is no line's start, and a receipt of another consumer, are refused.
	q := StreamQuery{After: p(int64(half) + 3)}
	if err := l.client("s").readFrom(context.Background(), &bytes.Buffer{}, &q, nil); !errors.Is(err, errStreamNoLine) {
		t.Fatalf("a place in a line: %v", err)
	}
	ks[0].name = "c1"
	if _, err := ks[0].run(0); err == nil || !strings.Contains(err.Error(), "consumer") {
		t.Fatalf("another consumer's receipt: %v", err)
	}
	l.verified("s", 0)
}

// Appends go on while consumers read and acknowledge; in the end each has every line once.
func TestDF226ConcurrentAppend(t *testing.T) {
	l := newDF177Lab(t)
	rnd := rand.New(rand.NewSource(7))
	data := df177Lines(rnd, 6000)
	cfg := df177Config()
	cfg.Batch = 900
	var wrote atomic.Int64
	cfg.Acked = func(end int64) { wrote.Store(end) }
	done := make(chan error, 1)
	go func() {
		_, err := l.client("a").append(context.Background(), bytes.NewReader(data), cfg)
		done <- err
	}()
	for wrote.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	ks := []*df226Consumer{l.consumer("a", "one"), l.consumer("a", "two")}
	ks[1].sel = StreamSelect{Series: []string{"s0"}}
	var wg sync.WaitGroup
	for _, k := range ks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewSource(int64(len(k.name))))
			for range 6 {
				if _, err := k.run(int64(r.Intn(30))); err != nil && !errors.Is(err, context.Canceled) && !strings.Contains(err.Error(), "context canceled") {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	mustOK(t, <-done)
	for i, k := range ks {
		if _, err := k.run(0); err != nil {
			t.Fatal(err)
		}
		if want := df177Reference(data, nil, nil, k.sel.Series); i == 0 && !bytes.Equal(k.out(), data) || i == 1 && !bytes.Equal(k.out(), want) {
			t.Fatalf("consumer %d: %d bytes", i, len(k.out()))
		}
	}
	// Two runs of one consumer at once: one of them is stopped by the server's receipt, and the file stays exact.
	more := df177Lines(rnd, 3000)
	l.add("a", more, df177Config())
	data = append(data, more...)
	a, b := l.consumer("a", "same"), l.consumer("a", "same")
	_, err := a.run(0)
	mustOK(t, err)
	b.dir = t.TempDir()
	behind := ks[0].receipt()
	behind.Consumer = "same"
	mustOK(t, os.WriteFile(filepath.Join(b.dir, "receipt"), streamLine(behind), 0o644)) // behind a
	mustOK(t, os.WriteFile(filepath.Join(b.dir, "out"), ks[0].out(), 0o644))
	b.every = 1
	if _, err := b.run(0); !errors.Is(err, errStreamConflict) {
		t.Fatalf("a second consumer of that name: %v", err)
	}
	if !bytes.Equal(a.out(), data) {
		t.Fatal("the first consumer's output")
	}
}

// Holds keep what their consumer has not taken while their lease lasts; then retention drops it and the hold with it, and
// the consumer is told: it fails, goes on with the gap counted, or reads it from a copy that has it.
func TestDF226Retention(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	rnd := rand.New(rand.NewSource(3))
	data := df177Lines(rnd, 6000)
	cfg := df177Config()
	third := len(data)/3 + bytes.IndexByte(data[len(data)/3:], '\n') + 1
	l.add("r", data[:third], cfg)
	clock := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	now := func() time.Time { return clock }
	k := l.consumer("r", "lagging")
	k.hold, k.now = time.Hour, now
	_, err := k.run(0)
	mustOK(t, err)
	fast := l.consumer("r", "fast")
	fast.hold, fast.now = time.Hour, now
	l.add("r", data[third:], cfg)
	_, err = fast.run(0)
	mustOK(t, err)
	retain := l.client("r")
	retain.now = now
	res, err := retain.retain(ctx, nil, 0, false)
	if err != nil || !strings.HasPrefix(res.HeldBy, "consumer/lagging/") || res.Start > int64(third) || len(res.Expired) > 0 {
		t.Fatalf("held: %+v, %v", res, err)
	}
	list, err := l.client("r").consumers(ctx)
	if err != nil || len(list) != 2 || list[0].Name != "fast" || list[0].Lag != 0 || list[1].Lag != int64(len(data)-third) || list[1].Hold == nil || *list[1].Hold > int64(third) {
		t.Fatalf("%+v, %v", list, err)
	}
	l.verified("r", 0) // holds are pins without bytes, which an older program keeps for good
	cat, _ := l.client("r").catalog(ctx)
	if _, err := parseStreamCatalog(cat.bytes()); err != nil {
		t.Fatal(err)
	}

	// A copy of the stream on another server, as a replica or a restore would have it: its own prefix here.
	copyStream(t, l, "r", "copy")

	// The lagging consumer stops renewing; its lease ends, and retention drops what it held.
	clock = clock.Add(2 * time.Hour)
	res, err = retain.retain(ctx, nil, 0, false)
	if err != nil || res.Segments == 0 || len(res.Expired) != 2 || res.HeldBy != "" {
		t.Fatalf("after the lease: %+v, %v", res, err)
	}
	if _, err := k.run(0); !errors.Is(err, errStreamExpired) {
		t.Fatalf("an expired place: %v", err)
	}
	if !bytes.Equal(k.out(), data[:third]) {
		t.Fatal("a failed run wrote")
	}
	// From the copy, what was dropped here; then on here. The file is the whole stream.
	withBack := *k
	withBack.back = l.client("copy")
	got, err := withBack.run(0)
	if err != nil || got.Fallback != res.Start-int64(third) || !strings.HasPrefix(got.Proven, "fallback-") || !bytes.Equal(k.out(), data) {
		t.Fatalf("%+v, %v: %d bytes", got, err, len(k.out()))
	}
	// Another consumer that was behind goes on from the start, and counts the gap.
	l2 := l.consumer("r", "gap")
	l2.dir, l2.now = t.TempDir(), now
	mustOK(t, os.WriteFile(filepath.Join(l2.dir, "receipt"), streamLine(k.results[0].Cursor), 0o644))
	mustOK(t, os.WriteFile(filepath.Join(l2.dir, "out"), data[:third], 0o644))
	l2.name = "" // the receipt's own consumer; nothing on the server
	l2.resync = "earliest"
	got, err = l2.run(0)
	if err != nil || got.Gap != res.Start-int64(third) || got.Cursor.Gap != got.Gap || !bytes.Equal(l2.out(), append(slices226(data[:third]), data[res.Start:]...)) {
		t.Fatalf("%+v, %v", got, err)
	}
}

func slices226(b []byte) []byte { return append([]byte(nil), b...) }

// copyStream copies a stream's objects under another prefix, as a byte-for-byte copy.
func copyStream(t *testing.T, l *df177Lab, from, to string) {
	t.Helper()
	cfg := l.cfg
	cfg.Bucket = "b"
	keys, err := listSourceObjects(cfg, from+"/")
	mustOK(t, err)
	for _, k := range keys {
		code, body, _ := l.do(http.MethodGet, k.Key, nil, nil)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", k.Key, code)
		}
		if code, _, _ := l.do(http.MethodPut, to+strings.TrimPrefix(k.Key, from), []byte(body), nil); code != http.StatusOK {
			t.Fatalf("put %s: %d", k.Key, code)
		}
	}
}

// A receipt goes on in a copy restored on another server from a capture: exactly where the copy has the place, and
// with a clear refusal where it is behind, has other bytes, or is another stream.
func TestDF226Restore(t *testing.T) {
	ctx := context.Background()
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	mustOK(t, a.CreateBucket("b"))
	mustOK(t, b.CreateBucket("b"))
	stream := func(cfg syncClientConfig, name string) *streamClient {
		c, err := newStreamClient(cfg, "s3://b/"+name)
		mustOK(t, err)
		return c
	}
	rnd := rand.New(rand.NewSource(11))
	data := df177Lines(rnd, 6000)
	cfg := df177Config()
	cut := func(f float64) int { n := int(float64(len(data)) * f); return n + bytes.IndexByte(data[n:], '\n') + 1 }
	one, two := cut(0.3), cut(0.6)
	_, err := stream(ca, "log").append(ctx, bytes.NewReader(data[:one]), cfg)
	mustOK(t, err)
	capture := func(series string) *CaptureResult {
		return df179Take(t, a, series, CaptureMember{Name: "log", Kind: "snapshot", Bucket: "b", Prefix: "log"})
	}
	first := capture("")
	_, err = stream(ca, "log").append(ctx, bytes.NewReader(data[one:two]), cfg)
	mustOK(t, err)
	dir := t.TempDir()
	consume := func(c *streamClient, name string) (StreamConsumed, error) {
		f, err := os.OpenFile(filepath.Join(dir, "out"), os.O_RDWR|os.O_CREATE, 0o644)
		mustOK(t, err)
		defer f.Close()
		return c.consume(ctx, StreamConsume{Consumer: name, Receipt: filepath.Join(dir, "receipt"), File: f, Every: 4 << 10})
	}
	_, err = consume(stream(ca, "log"), "app")
	mustOK(t, err)
	second := capture(first.Series)
	_, err = stream(ca, "log").append(ctx, bytes.NewReader(data[two:]), cfg)
	mustOK(t, err)
	third := capture(first.Series)
	for _, c := range []*CaptureResult{first, second, third} {
		_, err := sendCapture(rootTransferConfig{Source: ca, Dest: cb, ID: c.Series, Generation: c.Generation, Workers: 2})
		mustOK(t, err)
	}
	dest := cb
	dest.Bucket = "b"
	for i, c := range []*CaptureResult{first, second, third} {
		res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cb, SnapshotID: c.Members[0].ID, Dest: dest, DestPrefix: []string{"older", "same", "newer"}[i]})
		if err != nil || len(res.Failures) > 0 {
			t.Fatalf("%+v %v", res, err)
		}
	}
	mustOK(t, a.Close())
	// The copy restored before the consumer's place lacks what it took.
	if _, err := consume(stream(cb, "older"), "app"); !errors.Is(err, errStreamAhead) {
		t.Fatalf("an older copy: %v", err)
	}
	// One with more after it: the consumer goes on there, exactly.
	res, err := consume(stream(cb, "newer"), "app")
	if err != nil || res.From != int64(two) || res.Cursor.Offset != int64(len(data)) {
		t.Fatalf("%+v, %v", res, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "out")); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("%d bytes, %v", len(got), err)
	}
	// A history that went another way after the older copy: same id, other bytes before the place.
	other := df177Lines(rand.New(rand.NewSource(12)), 4000)
	_, err = stream(cb, "older").append(ctx, bytes.NewReader(other), cfg)
	mustOK(t, err)
	cur, _ := readStreamReceipt(filepath.Join(dir, "receipt"))
	cur.StreamPoint = res.Cursor.StreamPoint
	for _, pt := range []StreamPoint{res.Cursor.StreamPoint, df226Point(t, stream(cb, "same"), int64(two))} {
		c := *cur
		c.StreamPoint = pt
		cat, err := stream(cb, "older").catalog(ctx)
		mustOK(t, err)
		if _, err := stream(cb, "older").prove(ctx, cat, &c, nil); !errors.Is(err, errStreamDiverged) && !errors.Is(err, errStreamAhead) {
			t.Fatalf("a different history at %d: %v", pt.Offset, err)
		}
	}
	// Another stream.
	_, err = stream(cb, "else").append(ctx, bytes.NewReader(data[:one]), cfg)
	mustOK(t, err)
	if _, err := consume(stream(cb, "else"), "app"); !errors.Is(err, errStreamOther) {
		t.Fatalf("another stream: %v", err)
	}
}

// df226Point is the place a consumer of the whole stream has at the end of a read up to until.
func df226Point(t *testing.T, c *streamClient, until int64) StreamPoint {
	t.Helper()
	q := StreamQuery{Until: until}
	if err := c.readFrom(context.Background(), &bytes.Buffer{}, &q, nil); err != nil {
		t.Fatal(err)
	}
	return q.reach
}

func FuzzDF226Receipt(f *testing.F) {
	f.Add([]byte(`{"zeros3_stream_cursor":1,"stream":"x","offset":10,"proof":{"base":0,"covered":0,"link":"` + strings.Repeat("a", 64) + `","rest":"` + strings.Repeat("b", 64) + `"},"seq":1,"output_bytes":10,"delivery":"at-least-once","time":""}`))
	f.Add([]byte(`{"zeros3_stream_cursor":1,"stream":"x","offset":0,"proof":{"base":0,"covered":0,"link":"","rest":""},"seq":0,"output_bytes":0,"delivery":"","time":""}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		c, err := parseStreamCursor(b)
		if err != nil {
			return
		}
		again, err := parseStreamCursor(streamLine(c))
		if err != nil || again.Offset != c.Offset || again.Proof != c.Proof || again.Stream != c.Stream {
			t.Fatalf("%v: %+v", err, again)
		}
		if c.Proof.Base+c.Proof.Covered > c.Offset {
			t.Fatal("a proof past its place")
		}
	})
}

// A consumer goes on after its stream's packs went to a remote tier and the server restarted: what it had not taken is
// read from the remote, exactly, and its place is proven there as anywhere.
func TestDF226ColdTier(t *testing.T) {
	// Segments roll at 256 KiB and are sealed at every close: they are packs, and the older ones keep no live manifest.
	oldTarget, oldSeal := segTargetBytes, segMinSealBytes
	segTargetBytes, segMinSealBytes = 256<<10, 1
	t.Cleanup(func() { segTargetBytes, segMinSealBytes = oldTarget, oldSeal })
	dir := t.TempDir()
	store, err := OpenStore(dir)
	mustOK(t, err)
	l := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	rnd := rand.New(rand.NewSource(17))
	data := df177Lines(rnd, 60000)
	cfg := df177Config()
	cfg.Segment, cfg.Block, cfg.Batch = 1<<20, 16<<10, 64<<10
	fifth := len(data)/5 + bytes.IndexByte(data[len(data)/5:], '\n') + 1
	l.add("c", data[:fifth], cfg)
	k := l.consumer("c", "cold")
	_, err = k.run(0)
	mustOK(t, err)
	l.add("c", data[fifth:], cfg) // the consumer is behind by all of this
	from := k.receipt()
	l.ts.Close()
	mustOK(t, store.Close())
	_, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	r := newDF22Remote(t)
	link := &df167Link{upstream: r.url}
	srv := httptestServer(t, link)
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: srv, Bucket: r.bucket, Prefix: "df226", Region: "us-east-1"}))
	store = df167Open(t, dir)
	rep, err := store.remoteOffload(df167Opt())
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatalf("nothing offloaded: %+v", rep)
	}
	t.Logf("offloaded %d packs, %d bytes; %d kept for metadata", rep.Packs, rep.PackBytes, rep.KeptMetadata)
	mustOK(t, store.Close())
	store = df167Open(t, dir) // a restart: nothing local but stubs and metadata
	l2 := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l2.cfg = syncClientConfig{Endpoint: l2.ts.URL, Region: defaultRegion, Creds: Credentials{l2.signer.accessKey, l2.signer.secretKey}}
	k.l = l2
	got0 := link.got.Load()
	res, err := k.run(0)
	mustOK(t, err)
	if !bytes.Equal(k.out(), data) || res.From != from.Offset || res.From != int64(fifth) {
		t.Fatalf("%+v: %d bytes", res, len(k.out()))
	}
	if link.got.Load() == got0 {
		t.Fatal("nothing came from the remote")
	}
	t.Logf("resumed at %d of %d: %d bytes from the remote for %d of the stream (%+v)", res.From, len(data), link.got.Load()-got0, int64(len(data))-res.From, res.Stats)
	l2.verified("c", 0)
}

func httptestServer(t *testing.T, h http.Handler) string {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

// Places are proven by the read that goes on from them: in a closed segment and in the open one, by the index or, where
// it is lost, by the bytes. A receipt with other bytes or frames before its place writes nothing.
func TestDF226Proofs(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	data := df177Lines(rand.New(rand.NewSource(21)), 5000)
	cfg := df177Config()
	l.add("p", data, cfg)
	cat, err := l.client("p").catalog(ctx)
	mustOK(t, err)
	seg := cat.segs[2]
	// Places: the end of a frame inside a closed segment, the end of a closed segment, a line in the open segment.
	var mid StreamPoint
	idx, _, _, _, err := l.client("p").get(ctx, fmt.Sprintf("p/idx/%020d", seg.Base), 0, -1, new(int64))
	mustOK(t, err)
	blocks, _, _, _, _, err := streamFrames(idx, cat.chain(seg.Base), -1)
	mustOK(t, err)
	var ended StreamPoint // the segment's end, as a receipt taken before it was closed proves it: frames, then bytes
	for _, b := range blocks {
		if b.frame && b.off+b.size < seg.Size && mid.Offset == 0 {
			mid = StreamPoint{Offset: seg.Base + b.off + b.size, Proof: StreamProof{seg.Base, b.off + b.size, fmt.Sprintf("%x", b.link), streamEmptySum}}
		}
		if b.frame && b.off+b.size < seg.Size {
			sum := sha256.Sum256(data[seg.Base+b.off+b.size : seg.Base+seg.Size])
			ended = StreamPoint{Offset: seg.Base + seg.Size, Proof: StreamProof{seg.Base, b.off + b.size, fmt.Sprintf("%x", b.link), fmt.Sprintf("%x", sum)}}
		}
	}
	tail := l.consumer("p", "")
	_, err = tail.run(0)
	mustOK(t, err)
	half := len(data) / 2
	more := append(slices226(data), df177Lines(rand.New(rand.NewSource(22)), 3000)...)
	l.add("p", more[len(data):], cfg)
	points := map[string]StreamPoint{"frame": mid, "row": df226Point(t, l.client("p"), seg.Base+seg.Size), "tail": tail.receipt().StreamPoint, "ended": ended}
	p := func(v int64) *int64 { return &v }
	for name, pt := range points {
		if pt.Offset == 0 {
			t.Fatalf("no %s place", name)
		}
		cur := StreamCursor{Version: 1, Stream: cat.ID, StreamPoint: pt}
		for _, sel := range []StreamSelect{{}, {From: p(int64(half) * 1000)}} {
			got, how := df226From(t, l, "p", &cur, sel)
			want := more[pt.Offset:]
			if sel.From != nil {
				want = df177Reference(append(slices226(df177Mark(more[:pt.Offset])), want...), sel.From, nil, nil)
				if m := df177Reference(df177Mark(more[:pt.Offset]), sel.From, nil, nil); len(m) > 0 {
					want = want[len(m):]
				}
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s %+v (%s): %d bytes, want %d", name, sel, how, len(got), len(want))
			}
		}
		for i, bad := range []func(*StreamCursor){
			func(c *StreamCursor) { c.Proof.Rest = strings.Repeat("0", 64) },
			func(c *StreamCursor) { c.Proof.Link = strings.Repeat("1", 64) },
		} {
			c := cur
			bad(&c)
			k := l.consumer("p", "")
			mustOK(t, os.WriteFile(filepath.Join(k.dir, "receipt"), streamLine(&c), 0o644))
			if _, err := k.run(0); !errors.Is(err, errStreamDiverged) || len(k.out()) > 0 {
				t.Fatalf("%s, tampered %d: %v, %d bytes", name, i, err, len(k.out()))
			}
		}
	}
	// Indexes lost: places are proven by the bytes, read whole, and the reads go on exactly.
	tail2 := l.consumer("p", "")
	_, err = tail2.run(0)
	mustOK(t, err)
	extra := df177Lines(rand.New(rand.NewSource(23)), 20)
	l.add("p", extra, cfg)
	more = append(more, extra...)
	now, _ := l.client("p").catalog(ctx)
	tp := tail2.receipt().StreamPoint
	if tp.Proof.Base != now.end {
		t.Fatalf("the tail's place %+v is not in the open segment %d", tp, now.end)
	}
	for _, base := range []int64{now.end, seg.Base} {
		if code, _, _ := l.do(http.MethodDelete, fmt.Sprintf("p/idx/%020d", base), nil, nil); code != http.StatusNoContent && code != http.StatusOK {
			t.Fatalf("delete: %d", code)
		}
	}
	for _, pt := range []StreamPoint{tp, mid} {
		cur := StreamCursor{Version: 1, Stream: cat.ID, StreamPoint: pt}
		if got, _ := df226From(t, l, "p", &cur, StreamSelect{}); !bytes.Equal(got, more[pt.Offset:]) {
			t.Fatalf("lost index at %d: %d bytes", pt.Offset, len(got))
		}
		c := cur
		c.Proof.Link = strings.Repeat("2", 64)
		k := l.consumer("p", "")
		mustOK(t, os.WriteFile(filepath.Join(k.dir, "receipt"), streamLine(&c), 0o644))
		if _, err := k.run(0); !errors.Is(err, errStreamDiverged) || len(k.out()) > 0 {
			t.Fatalf("lost index, other frames at %d: %v", pt.Offset, err)
		}
	}
}

func df226From(t *testing.T, l *df177Lab, stream string, cur *StreamCursor, sel StreamSelect) ([]byte, string) {
	t.Helper()
	k := l.consumer(stream, "")
	k.sel = sel
	c := *cur
	if sel.From != nil {
		c.Select = &sel
	}
	mustOK(t, os.WriteFile(filepath.Join(k.dir, "receipt"), streamLine(&c), 0o644))
	res, err := k.run(0)
	if err != nil {
		t.Fatalf("from %d: %v", cur.Offset, err)
	}
	return k.out(), res.Proven
}
