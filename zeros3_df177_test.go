package main

// DF177: ordered streams (section 16zg). Selections equal those of a separate scan of the original lines, by every way of
// reading; exports are the bytes that were appended; what an interrupted writer, a lost or damaged index, a second writer
// or a retention step leaves is either read exactly or refused.

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type df177Lab struct {
	*df143Lab
	cfg syncClientConfig
}

func newDF177Lab(t *testing.T) *df177Lab {
	t.Helper()
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	l := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	return l
}

func (l *df177Lab) client(name string) *streamClient {
	c, err := newStreamClient(l.cfg, "s3://b/"+name)
	if err != nil {
		l.t.Fatal(err)
	}
	return c
}

var df177Rule = streamRule{Match: `^(?P<time>\d+) (?P<series>\S+) `, TimeFormat: "unix_us"}

func df177Config() StreamAppendConfig {
	return StreamAppendConfig{Rule: df177Rule, Segment: 24 << 10, Block: 2 << 10, Batch: 1500, At: -1}
}

func (l *df177Lab) add(name string, data []byte, cfg StreamAppendConfig) int64 {
	l.t.Helper()
	end, err := l.client(name).append(context.Background(), bytes.NewReader(data), cfg)
	if err != nil {
		l.t.Fatalf("append: %v", err)
	}
	return end
}

func (l *df177Lab) read(name, wire string, q StreamQuery) ([]byte, StreamStats) {
	l.t.Helper()
	c := l.client(name)
	c.wire = wire
	var out bytes.Buffer
	if err := c.read(context.Background(), &out, q); err != nil {
		l.t.Fatalf("read %+v: %v", q, err)
	}
	return out.Bytes(), c.stats
}

// df177Lines makes lines of which some are late, repeated, continuations or of many series; the first few have no time.
func df177Lines(rnd *rand.Rand, n int) []byte {
	var b bytes.Buffer
	b.WriteString("# head\nno time here\n")
	last := ""
	for i := range n {
		at := int64(i) * 1000
		switch rnd.Intn(20) {
		case 0:
			at -= int64(rnd.Intn(n)) * 1000 // late, or before 1970
			at = max(at, 0)
		case 1:
			b.WriteString(last)
			continue
		case 2:
			fmt.Fprintf(&b, "\tat frame %d\n\n", rnd.Intn(100))
			continue
		}
		s := fmt.Sprintf("s%d", rnd.Intn(4))
		if rnd.Intn(4) == 0 {
			s = fmt.Sprintf("rare%d", rnd.Intn(n))
		}
		last = fmt.Sprintf("%d %s value %x\n", at, s, rnd.Int63())
		b.WriteString(last)
	}
	return b.Bytes()
}

// df177Reference selects by the definition, without any code of the engine.
func df177Reference(data []byte, from, to *int64, series []string) []byte {
	re := regexp.MustCompile(`^(\d+) (\S+) `)
	var out []byte
	sel := false
	for _, line := range strings.SplitAfter(string(data), "\n") {
		if m := re.FindStringSubmatch(line); m != nil {
			at, _ := strconv.ParseInt(m[1], 10, 64)
			sel = (from == nil || at >= *from) && (to == nil || at < *to) && (len(series) == 0 || slices.Contains(series, m[2]))
		}
		if sel {
			out = append(out, line...)
		}
	}
	return out
}

func df177Queries(rnd *rand.Rand, n int) (qs []StreamQuery) {
	p := func(v int64) *int64 { return &v }
	for range 12 {
		from := int64(rnd.Intn(n)) * 1000
		s := []string{fmt.Sprintf("s%d", rnd.Intn(4)), fmt.Sprintf("rare%d", rnd.Intn(n))}
		qs = append(qs, StreamQuery{From: p(from), To: p(from + int64(n)*10)}, StreamQuery{From: p(from)}, StreamQuery{To: p(from)},
			StreamQuery{Series: s[:1]}, StreamQuery{Series: s[1:]}, StreamQuery{From: p(from), To: p(from + int64(n)*100), Series: s})
	}
	return append(qs, StreamQuery{Series: []string{"absent"}}, StreamQuery{From: p(5000), To: p(5000)}, StreamQuery{From: p(int64(n) * 2000)})
}

func (l *df177Lab) check(name string, data []byte, seed int64, n int) {
	l.t.Helper()
	if got, _ := l.read(name, "", StreamQuery{}); !bytes.Equal(got, data) {
		l.t.Fatalf("export: %d bytes, want %d", len(got), len(data))
	}
	for i, q := range df177Queries(rand.New(rand.NewSource(seed)), n) {
		wire := []string{"raw", "deflate", "get"}[i%3]
		if got, _ := l.read(name, wire, q); !bytes.Equal(got, df177Reference(data, q.From, q.To, q.Series)) {
			l.t.Fatalf("query %d (%s) %+v: a scan selects something else", i, wire, q)
		}
	}
}

func (l *df177Lab) verified(name string, repaired int) StreamVerification {
	l.t.Helper()
	v, err := l.client(name).verify(context.Background(), repaired > 0)
	if err != nil || len(v.Problems) > 0 || v.Repaired != repaired {
		l.t.Fatalf("verify: %+v, %v (want %d repaired)", v, err, repaired)
	}
	return v
}

func TestDF177StreamExact(t *testing.T) {
	l := newDF177Lab(t)
	rnd := rand.New(rand.NewSource(1))
	const n = 3000
	data := df177Lines(rnd, n)
	cfg := df177Config()
	// Runs that end at any line, down to one line each; the tail that no frame covers changes size.
	for rest, end := data, int64(0); len(rest) > 0; {
		k := min(len(rest), 1+rnd.Intn(20000)*rnd.Intn(2))
		k += bytes.IndexByte(rest[k-1:], '\n')
		cfg.Batch, cfg.At = 1+rnd.Intn(4000), end
		if end = l.add("x", rest[:k], cfg); end != int64(len(data)-len(rest)+k) {
			t.Fatalf("ends at %d", end)
		}
		rest = rest[k:]
	}
	l.check("x", data, 2, n)
	if v := l.verified("x", 0); v.Bytes != int64(len(data)) || v.Segments < 4 {
		t.Fatalf("verified %+v", v)
	}
	// Any S3 client has the stream: the segments in name order.
	var plain []byte
	cat, err := l.client("x").catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range cat.segs {
		plain = append(plain, l.get(fmt.Sprintf("x/log/%020d", s.Base))...)
	}
	if plain = append(plain, l.get(fmt.Sprintf("x/log/%020d", cat.end))...); !bytes.Equal(plain, data) {
		t.Fatal("the segments are not the stream")
	}
	// The index does not depend on how the lines arrived.
	cfg.At, cfg.Batch = -1, 1<<20
	l.add("y", data, cfg)
	other, _ := l.client("y").catalog(context.Background())
	for i, s := range cat.segs {
		if o := other.segs[i]; o.Base != s.Base || o.Size != s.Size || o.Records != s.Records || !slices.Equal(o.Times, s.Times) {
			t.Fatalf("segment %d differs: %+v, %+v", i, s, o)
		}
	}
	// A narrow selection reads little.
	from, to := int64(n)*500, int64(n)*500+5000
	if _, st := l.read("x", "raw", StreamQuery{From: &from, To: &to}); st.DataBytes > int64(len(data))/3 {
		t.Fatalf("%d of %d bytes were read for five records", st.DataBytes, len(data))
	}

	bad := cfg
	bad.Rule.TimeFormat = "unix"
	if _, err := l.client("x").append(context.Background(), strings.NewReader("1 a b\n"), bad); err == nil {
		t.Fatal("another rule was accepted")
	}
	bad = cfg
	bad.At = 5
	if _, err := l.client("x").append(context.Background(), strings.NewReader("1 a b\n"), bad); err == nil {
		t.Fatal("appended at another end")
	}
	if end, err := l.client("x").append(context.Background(), strings.NewReader("1 a b\nhalf"), cfg); err == nil || end != int64(len(data))+6 {
		t.Fatalf("a last line without its end: %d, %v", end, err)
	}
	l.check("x", append(slices.Clone(data), "1 a b\n"...), 3, n)
	if _, err := l.client("none").catalog(context.Background()); !errors.Is(err, errNoStream) {
		t.Fatal(err)
	}
}

func TestDF177Rules(t *testing.T) {
	for _, c := range []struct {
		s, format string
		want      string
	}{
		{"2024-02-03T04:05:06Z", "", "2024-02-03T04:05:06Z"}, {"2024-02-03 04:05:06", "", "2024-02-03T04:05:06Z"},
		{"2024-02-03 04:05:06,789", "", "2024-02-03T04:05:06.789Z"}, {"2024-02-03T04:05:06.5+02:00", "", "2024-02-03T02:05:06.5Z"},
		{"2024-02-03T04:05:06-0200", "", ""}, {"2024-02-30T04:05:06Z", "", ""}, {"", "", ""}, {"1.5", "unix", "1970-01-01T00:00:01.5Z"},
		{"-1", "unix", "1969-12-31T23:59:59Z"}, {"1700000000123", "unix_ms", "2023-11-14T22:13:20.123Z"}, {"1700000000123456789", "unix_ns", "2023-11-14T22:13:20.123456Z"},
		{"9223372036854775807", "unix", ""}, {"-9223372036854775808", "unix_us", ""}, {"NaN", "unix", ""}, {"1e300", "unix", ""},
		{"Dec 10 06:55:46", "Jan _2 15:04:05", "0000-12-10T06:55:46Z"},
	} {
		at, ok := streamTime([]byte(c.s), c.format)
		if ok != (c.want != "") || ok && streamPrint(at) != c.want {
			t.Errorf("%q (%s): %v %s, want %q", c.s, c.format, ok, streamPrint(at), c.want)
		}
	}
	p, err := newStreamParser(streamRule{Time: "meta.at", Series: "host", TimeFormat: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		`{"host":"a\u00e9","meta":{"at":12.5}}`: "aé", `{"meta":{"at":"12.5"},"host":7}`: "7", `{"meta":{"at":12.5}}`: "", `{"host":"a"}`: "!",
		`{"host":"a","meta":3}`: "!", `text`: "!", `{"meta":{"at":null}}`: "!",
	} {
		if m, ok := p.line([]byte(line)); ok != (want != "!") || ok && (string(m.series) != want || m.time != 12500000) {
			t.Errorf("%s: %+v %v", line, m, ok)
		}
	}
	for _, r := range []streamRule{{}, {Match: "("}, {Match: "(?P<when>.)"}, {Match: "(?P<time>.)", Time: "t"}, {Match: "(?P<time>.)", Series: "t"}} {
		if _, err := newStreamParser(r); err == nil {
			t.Errorf("%+v was accepted", r)
		}
	}
}

func TestDF177Index(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	for _, n := range []int{0, 1, 2, 100, 3000} {
		hs := make([]uint64, n)
		for i := range hs {
			hs[i] = streamHash(strconv.AppendInt(nil, rnd.Int63(), 10))
		}
		slices.Sort(hs)
		for _, limit := range []int{1 << 20, n} {
			s, ok := newStreamSet(hs, limit)
			if !ok {
				t.Fatalf("%d hashes do not fit in %d bytes", n, limit)
			}
			for _, h := range hs {
				if !s.has(h) {
					t.Fatal("a member is missing")
				}
			}
			wrong := 0
			for range 20000 {
				if s.has(streamHash(strconv.AppendInt(nil, -rnd.Int63(), 10))) {
					wrong++
				}
			}
			if wrong > 2*20000>>s.p+20 {
				t.Fatalf("%d of 20000 strangers (n %d, p %d)", wrong, n, s.p)
			}
		}
	}
	if _, ok := newStreamSet(make([]uint64, 1000), 100); ok {
		t.Fatal("a set above its limit")
	}
	for range 2000 {
		var in []streamSpan
		at := int64(-500)
		for range 1 + rnd.Intn(12) {
			at += int64(rnd.Intn(100))
			in = append(in, streamSpan{at, at + int64(rnd.Intn(60))})
		}
		out := streamCover(in)
		for i, s := range out {
			if s.lo > s.hi || i > 0 && s.lo <= out[i-1].hi {
				t.Fatalf("%v to %v", in, out)
			}
		}
		for _, s := range in {
			if len(out) > streamIntervals || !slices.ContainsFunc(out, func(o streamSpan) bool { return o.lo <= s.lo && s.hi <= o.hi }) {
				t.Fatalf("%v does not cover %v", out, s)
			}
		}
	}
	// One late time does not widen a block.
	if got := streamCover([]streamSpan{{5, 5}, {1000, 1000}, {1001, 1003}}); !slices.Equal(got, []streamSpan{{5, 5}, {1000, 1003}}) {
		t.Fatal(got)
	}

	h := &streamHeader{Version: 1, ID: "x", Rule: df177Rule, Segment: 1 << 20, Block: 1 << 10}
	p, _ := newStreamParser(h.Rule)
	x := h.indexer(p, 0, streamMark{})
	data := df177Lines(rnd, 500)
	x.add(data)
	x.finish()
	idx := bytes.Join(x.frames, nil)
	blocks, at, done, link, end, err := streamFrames(idx, h.chain(0), -1)
	if err != nil || at != len(idx) || done != int64(len(data)) || link != x.chain || end.time != x.mark.time || len(blocks) < 9 {
		t.Fatal(at, done, err)
	}
	for i := range idx {
		b := bytes.Clone(idx)
		b[i] ^= 1 << rnd.Intn(8)
		if _, _, _, _, _, err := streamFrames(b, h.chain(0), -1); !errors.Is(err, errStreamIndex) {
			t.Fatalf("a changed byte at %d: %v", i, err)
		}
	}
	if _, _, _, _, _, err := streamFrames(idx, h.chain(1), -1); err == nil {
		t.Fatal("the index of another segment was accepted")
	}
}

func FuzzDF177Frames(f *testing.F) {
	h := &streamHeader{Version: 1, Rule: df177Rule, Block: 1 << 10}
	p, _ := newStreamParser(h.Rule)
	x := h.indexer(p, 0, streamMark{})
	x.add(df177Lines(rand.New(rand.NewSource(1)), 100))
	x.finish()
	f.Add(x.frames[0][8 : len(x.frames[0])-32])
	f.Fuzz(func(t *testing.T, payload []byte) { // with a right chain, so that what is inside is read
		chain := h.chain(0)
		b := append([]byte(streamIndexMagic), 0, 0, 0, 0)
		b[4], b[5], b[6] = byte(len(payload)+32), byte((len(payload)+32)>>8), byte((len(payload)+32)>>16)
		sum := sha256.Sum256(append(chain[:], payload...))
		b = append(append(b, payload...), sum[:]...)
		blocks, _, done, _, _, err := streamFrames(b, chain, -1)
		if err != nil {
			return
		}
		at := int64(0)
		for _, k := range blocks {
			if k.off != at || k.size <= 0 || len(k.spans) > streamIntervals {
				t.Fatalf("%+v", k)
			}
			at += k.size
			k.set.has(12345)
		}
		if at != done {
			t.Fatal(at, done)
		}
	})
}

// df177Break fails requests for which on answers true, before or after the server did them.
type df177Break struct {
	next  http.RoundTripper
	on    func(*http.Request) bool
	after bool
}

func (b *df177Break) RoundTrip(r *http.Request) (*http.Response, error) {
	if !b.on(r) {
		return b.next.RoundTrip(r)
	}
	if b.after {
		if resp, err := b.next.RoundTrip(r); err == nil {
			resp.Body.Close()
		}
	} else if r.Body != nil {
		r.Body.Close()
	}
	return nil, errors.New("cut")
}

// Whatever request is the last one, what was acknowledged is in the stream, readers agree with a scan, and the next run
// goes on.
func TestDF177Interrupted(t *testing.T) {
	defer func(d time.Duration) { peerRetryDelay = d }(peerRetryDelay)
	peerRetryDelay = time.Microsecond
	defer func(d time.Duration) { appendAfterWait = d }(appendAfterWait)
	appendAfterWait = 300 * time.Millisecond // appends behind one that was cut
	l := newDF177Lab(t)
	data := df177Lines(rand.New(rand.NewSource(3)), 2200)
	cfg := df177Config()
	t.Run("cut", func(t *testing.T) {
		for i := range 20 {
			t.Run(strconv.Itoa(i), func(t *testing.T) {
				t.Parallel()
				l := &df177Lab{df143Lab: &df143Lab{t: t, srv: l.srv, ts: l.ts, signer: l.signer}, cfg: l.cfg}
				name := fmt.Sprintf("cut%d", i)
				var sent, acked atomic.Int64
				fail := int64(1 + i*5/2)
				c := l.client(name)
				c.cfg.HTTPClient = &http.Client{Transport: &df177Break{http.DefaultTransport, func(r *http.Request) bool {
					return r.Method == http.MethodPut && sent.Add(1) >= fail
				}, i%2 == 1}}
				run := cfg
				run.Acked = acked.Store
				if _, err := c.append(context.Background(), bytes.NewReader(data), run); err == nil {
					t.Fatalf("%d requests were enough", sent.Load())
				}
				st, err := l.client(name).status(context.Background())
				if errors.Is(err, errNoStream) && acked.Load() == 0 {
					return
				}
				if err != nil || st.End < acked.Load() {
					t.Fatalf("ends at %d of %d acknowledged: %v", st.End, acked.Load(), err)
				}
				l.check(name, data[:st.End], int64(i), 2200)
				run = cfg
				run.At = st.End
				l.add(name, data[st.End:], run)
				l.check(name, data, int64(i), 2200)
				l.verified(name, 0)
			})
		}
	})
}

func TestDF177Writers(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	cfg := df177Config()
	cfg.Batch = 4000
	l.add("w", []byte("0 s0 first\n"), cfg)
	// Writers that take turns by accident: what each saw acknowledged is in the stream, whole and in its order.
	var wg sync.WaitGroup
	var mu sync.Mutex
	want := map[string]int{}
	for w := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for run := range 60 {
				var b bytes.Buffer
				id := fmt.Sprintf("w%d-%d", w, run)
				for i := range 30 {
					fmt.Fprintf(&b, "%d %s line %d\n", run*1000+i, id, i)
				}
				c := cfg
				var acked atomic.Bool
				c.Acked = func(int64) { acked.Store(true) }
				_, err := l.client("w").append(ctx, &b, c)
				mu.Lock()
				if err == nil {
					want[id] = 30
				} else if acked.Load() { // the segment ended inside the batch, and somebody else began the next
					want[id] = 1
				}
				mu.Unlock()
			}
		}()
	}
	stop := make(chan struct{})
	var reads sync.WaitGroup
	reads.Add(1)
	go func() { // a reader sees prefixes only
		defer reads.Done()
		var last []byte
		for {
			got, _ := l.read("w", "", StreamQuery{})
			if !bytes.HasPrefix(got, last) {
				t.Error("a read lost what an earlier one saw")
				return
			}
			last = got
			select {
			case <-stop:
				return
			default:
			}
		}
	}()
	wg.Wait()
	close(stop)
	reads.Wait()
	all, _ := l.read("w", "", StreamQuery{})
	for id, least := range want {
		got, _ := l.read("w", "", StreamQuery{Series: []string{id}})
		if n := bytes.Count(got, []byte("\n")); n < least || !bytes.Equal(got, df177Reference(all, nil, nil, []string{id})) {
			t.Fatalf("%s: %d lines, want %d", id, n, least)
		}
		for i, line := range strings.Split(strings.TrimSpace(string(got)), "\n") {
			if !strings.HasSuffix(line, fmt.Sprintf("line %d", i)) {
				t.Fatalf("%s: line %d is %q", id, i, line)
			}
		}
	}
	if len(want) < 10 {
		t.Fatalf("only %d runs got anywhere", len(want))
	}
	l.verified("w", 0)

	// A writer that stood still while its segment was filled, closed and dropped does not bring it back.
	c := l.client("old")
	data := df177Lines(rand.New(rand.NewSource(4)), 3000)
	gate, stuck := make(chan struct{}), make(chan struct{})
	first := true
	c.cfg.HTTPClient = &http.Client{Transport: &df177Break{http.DefaultTransport, func(r *http.Request) bool {
		if first && r.Method == http.MethodPut && strings.Contains(r.URL.RawQuery, "%2Flog%2F") {
			first = false
			close(stuck) // it has seen an empty segment, and is about to begin it
			<-gate
		}
		return false
	}, false}}
	done := make(chan error, 1)
	var late atomic.Int64
	run := df177Config()
	run.Acked = late.Store
	go func() {
		_, err := c.append(ctx, strings.NewReader("5 s1 late\n"), run)
		done <- err
	}()
	<-stuck
	l.add("old", data, df177Config())
	if _, err := l.client("old").retain(ctx, nil, 0, false); err != nil {
		t.Fatal(err)
	}
	close(gate)
	if err := <-done; !errors.Is(err, errStreamConflict) || late.Load() != 0 {
		t.Fatalf("acknowledged up to %d: %v", late.Load(), err)
	}
	cat, _ := l.client("old").catalog(ctx)
	if got, _ := l.read("old", "", StreamQuery{}); !bytes.Equal(got, data[cat.start:]) {
		t.Fatal("the stream changed")
	}
}

func TestDF177PinsRetention(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	rnd := rand.New(rand.NewSource(5))
	const n = 4000
	data := df177Lines(rnd, n)
	cfg := df177Config()
	half := len(data)/2 + bytes.IndexByte(data[len(data)/2:], '\n') + 1
	l.add("p", data[:half], cfg)
	pin, err := l.client("p").pin(ctx, "half", nil)
	if err != nil || pin.Start != 0 || pin.End != int64(half) || pin.Rest == "" {
		t.Fatalf("%+v, %v", pin, err)
	}
	if _, err := l.client("p").pin(ctx, "half", nil); err == nil {
		t.Fatal("a second pin of that name")
	}
	l.add("p", data[half:], cfg)
	readPin := func() {
		t.Helper()
		for i, q := range append(df177Queries(rnd, n)[:6], StreamQuery{}) {
			q.Pin, q.Digest = "half", pin.Digest
			want := data[:half]
			if q.selects() {
				want = df177Reference(want, q.From, q.To, q.Series)
			}
			if got, _ := l.read("p", []string{"raw", "get"}[i%2], q); !bytes.Equal(got, want) {
				t.Fatalf("pin, query %d: %d bytes, want %d", i, len(got), len(want))
			}
		}
	}
	readPin()

	before := int64(n) * 800
	res, err := l.client("p").retain(ctx, &before, -1, false)
	if err != nil || res.Segments != 0 || res.HeldBy != "half" {
		t.Fatalf("%+v, %v", res, err)
	}
	readPin()
	if err := l.client("p").unpin(ctx, "half"); err != nil {
		t.Fatal(err)
	}
	cat, _ := l.client("p").catalog(ctx)
	dry, err := l.client("p").retain(ctx, nil, 60<<10, true)
	if now, _ := l.client("p").catalog(ctx); err != nil || now.etag != cat.etag || dry.Segments == 0 || dry.Segments >= len(cat.segs)-1 {
		t.Fatalf("%+v, %v", dry, err)
	}
	// A step that stops after its commit is ended by the next; until then readers begin at the new start.
	c := l.client("p")
	c.cfg.HTTPClient = &http.Client{Transport: &df177Break{http.DefaultTransport, func(r *http.Request) bool {
		return r.Method == http.MethodDelete && path.Base(r.URL.Path) != fmt.Sprintf("%020d", 0)
	}, false}}
	if _, err := c.retain(ctx, nil, 60<<10, false); err == nil {
		t.Fatal("deletes were cut")
	}
	left := func(want StreamRetention) {
		t.Helper()
		if got, st := l.read("p", "", StreamQuery{}); !bytes.Equal(got, data[want.Start:]) || st.Start != want.Start {
			t.Fatalf("%d bytes from %d, want %d", len(got), st.Start, int64(len(data))-want.Start)
		}
		for i, q := range df177Queries(rnd, n)[:24] {
			// The line at the start may go on with a record that is gone: it still has its time and series.
			mark := df177Mark(data[:want.Start])
			with := df177Reference(append(slices.Clone(mark), data[want.Start:]...), q.From, q.To, q.Series)
			if sel := df177Reference(mark, q.From, q.To, q.Series); len(sel) > 0 {
				with = with[len(sel):]
			}
			if got, _ := l.read("p", "", q); !bytes.Equal(got, with) {
				t.Fatalf("query %d after retention: %d bytes, want %d", i, len(got), len(with))
			}
		}
	}
	left(dry)
	if st, _ := l.client("p").status(ctx); st.Unlisted != dry.Segments {
		t.Fatalf("%+v", st)
	}
	if res, err = l.client("p").retain(ctx, nil, 60<<10, false); err != nil || res.Segments != 0 {
		t.Fatalf("%+v, %v", res, err)
	}
	left(dry)
	now, _ := l.client("p").catalog(ctx)
	if len(now.segs) != len(cat.segs)-dry.Segments || now.start != dry.Start || now.size >= cat.size {
		t.Fatalf("the catalog keeps %d segments from %d", len(now.segs), now.start)
	}
	for _, s := range cat.segs[:dry.Segments] {
		for _, k := range []string{"log", "idx"} {
			if code, _, _ := l.do(http.MethodGet, fmt.Sprintf("p/%s/%020d", k, s.Base), nil, nil); code != http.StatusNotFound {
				t.Fatalf("%s of segment %d: %d", k, s.Base, code)
			}
		}
	}
	l.verified("p", 0)
	// By time: a segment goes when nothing in it is as new, so late lines keep theirs. The writer goes on.
	late := now.segs[1]
	at := late.Times[len(late.Times)-1][1]
	pin, err = l.client("p").pin(ctx, "part", &at)
	if err != nil || pin.Start > late.Base {
		t.Fatalf("%+v, %v", pin, err)
	}
	if res, err = l.client("p").retain(ctx, &at, -1, false); err != nil || res.Segments == 0 || res.Start > pin.Start || res.HeldBy != "" { // the pin begins where time stops retention
		t.Fatalf("%+v, %v", res, err)
	}
	if got, _ := l.read("p", "", StreamQuery{Pin: "part"}); !bytes.Equal(got, data[pin.Start:]) {
		t.Fatal("a pin from a time")
	}
	if res, err = l.client("p").retain(ctx, nil, 0, false); err != nil || res.Start != pin.Start || pin.Start == 0 || res.HeldBy != "part" {
		t.Fatalf("%+v, %v", res, err)
	}
	data = append(data, df177Lines(rnd, 1500)...)
	l.add("p", data[pin.End:], cfg)
	left(StreamRetention{Start: res.Start})
	if got, _ := l.read("p", "", StreamQuery{Pin: "part", Digest: pin.Digest}); !bytes.Equal(got, data[pin.Start:pin.End]) {
		t.Fatal("a pin after more appends")
	}
	l.verified("p", 0)
	// All closed segments may go.
	if err := l.client("p").unpin(ctx, "part"); err != nil {
		t.Fatal(err)
	}
	if res, err = l.client("p").retain(ctx, nil, 0, false); err != nil || res.Segments == 0 {
		t.Fatalf("%+v, %v", res, err)
	}
	left(res)
	data = append(data, df177Lines(rnd, 900)...)
	l.add("p", data[len(data)-(len(data)-int(l.end("p"))):], cfg)
	left(StreamRetention{Start: res.Start})
	l.verified("p", 0)
}

// A record of many lines: what retention leaves of it keeps its time and series. A read that retention overtakes says so.
func TestDF177LongRecord(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	var b bytes.Buffer
	b.WriteString("7000 s1 begins\n")
	for i := range 9000 {
		fmt.Fprintf(&b, "\tat frame %d\n", i)
	}
	data := b.Bytes()
	l.add("r", data, df177Config())
	res, err := l.client("r").retain(ctx, nil, 50<<10, false)
	if err != nil || res.Segments < 2 {
		t.Fatalf("%+v, %v", res, err)
	}
	l.verified("r", 0)
	more := []byte("8000 s2 next\n\tand its frame\n")
	l.add("r", more, df177Config())
	from, to := int64(7000), int64(7001)
	if got, _ := l.read("r", "", StreamQuery{From: &from, To: &to, Series: []string{"s1"}}); !bytes.Equal(got, data[res.Start:]) {
		t.Fatalf("%d bytes, want %d", len(got), int64(len(data))-res.Start)
	}
	if got, _ := l.read("r", "", StreamQuery{Series: []string{"s2"}}); !bytes.Equal(got, more) {
		t.Fatalf("%q", got)
	}
	if res, err = l.client("r").retain(ctx, nil, 0, false); err != nil {
		t.Fatal(err)
	}
	l.verified("r", 0) // no closed segment is left; the mark is the start's
	l.add("r", data, df177Config())
	l.verified("r", 0)

	cat, _ := l.client("r").catalog(ctx)
	var once sync.Once
	c := l.client("r")
	c.cfg.HTTPClient = &http.Client{Transport: &df177Break{http.DefaultTransport, func(r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, fmt.Sprintf("/idx/%020d", cat.end)) {
			once.Do(func() {
				l.add("r", data, df177Config())
				if _, err := l.client("r").retain(ctx, nil, 0, false); err != nil {
					t.Error(err)
				}
			})
		}
		return false
	}, false}}
	from = 1 << 40 // selects nothing in closed segments
	if err := c.read(ctx, io.Discard, StreamQuery{From: &from}); err == nil || !strings.Contains(err.Error(), "retention") {
		t.Fatalf("a read lost its end silently: %v", err)
	}
}

func (l *df177Lab) end(name string) int64 {
	st, err := l.client(name).status(context.Background())
	if err != nil {
		l.t.Fatal(err)
	}
	return st.End
}

// df177Mark is the last line of b that begins a record.
func df177Mark(b []byte) (mark []byte) {
	re := regexp.MustCompile(`^(\d+) (\S+) `)
	for _, line := range bytes.SplitAfter(b, []byte("\n")) {
		if re.Match(line) {
			mark = line
		}
	}
	return mark
}

func TestDF177Damage(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	data := df177Lines(rand.New(rand.NewSource(6)), 3000)
	l.add("d", data, df177Config())
	for { // until the open segment has frames, and more
		cat, err := l.client("d").catalog(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n := int64(len(data)) - cat.end; n > 9000 && n < 20000 {
			break
		}
		more := df177Lines(rand.New(rand.NewSource(int64(len(data)))), 60)
		l.add("d", more, df177Config())
		data = append(data, more...)
	}
	if _, err := l.client("d").pin(ctx, "all", nil); err != nil {
		t.Fatal(err)
	}
	cat, _ := l.client("d").catalog(ctx)
	put := func(key string, b []byte) {
		t.Helper()
		if code, body, _ := l.do(http.MethodPut, "d/"+key, b, nil); code != http.StatusOK {
			t.Fatal(code, body)
		}
	}
	// Indexes that are gone, cut, or another segment's: the segment is read whole, proven by its row, and they come back.
	keys := []string{fmt.Sprintf("idx/%020d", cat.segs[0].Base), fmt.Sprintf("idx/%020d", cat.segs[1].Base), fmt.Sprintf("idx/%020d", cat.segs[2].Base)}
	var was [][]byte
	for _, k := range keys {
		was = append(was, l.get("d/"+k))
	}
	l.do(http.MethodDelete, "d/"+keys[0], nil, nil)
	put(keys[1], was[1][:len(was[1])/2])
	put(keys[2], was[0])
	l.check("d", data, 8, 3000)
	warned := 0
	if err := l.client("d").read(ctx, io.Discard, StreamQuery{Warn: func(string) { warned++ }}); err != nil || warned != 3 {
		t.Fatal(warned, err)
	}
	if v, err := l.client("d").verify(ctx, false); err != nil || len(v.Problems) != 3 {
		t.Fatalf("%+v, %v", v, err)
	}
	l.verified("d", 3)
	for i, k := range keys {
		if !bytes.Equal(l.get("d/"+k), was[i]) {
			t.Fatalf("%s was made differently", k)
		}
	}
	// An index that fits its segment and the chain, but was not the one that was closed: a reader that believed it would miss lines.
	blind, _ := newStreamParser(streamRule{Match: "^(?P<time>\\d)(?P<series>)", TimeFormat: "unix"})
	x := cat.indexer(blind, cat.segs[1].Base, streamMark{})
	x.add(l.get(fmt.Sprintf("d/log/%020d", cat.segs[1].Base)))
	x.finish()
	put(keys[1], bytes.Join(x.frames, nil))
	l.check("d", data, 10, 3000)
	l.verified("d", 1)
	// The same for the open segment, also where a pin ends in it.
	open := fmt.Sprintf("idx/%020d", cat.end)
	kept := l.get("d/" + open)
	part, _ := l.client("d").catalog(ctx)
	if part.pins[0].Covered == 0 || part.pins[0].Covered == part.pins[0].End-cat.end {
		t.Fatal("the pin should end after a frame")
	}
	for _, b := range [][]byte{nil, kept[:len(kept)-1], was[0]} {
		if put(open, b); b == nil {
			l.do(http.MethodDelete, "d/"+open, nil, nil)
		}
		l.check("d", data, 9, 3000)
		if got, _ := l.read("d", "", StreamQuery{Pin: "all"}); !bytes.Equal(got, data) {
			t.Fatal("the pin without an index")
		}
		if b != nil {
			if _, err := l.client("d").append(ctx, strings.NewReader("1 a b\n"), df177Config()); !errors.Is(err, errStreamIndex) {
				t.Fatalf("appended behind a damaged index: %v", err)
			}
		}
	}
	l.verified("d", 1)
	if !bytes.Equal(l.get("d/"+open), kept) {
		t.Fatal("the open index was made differently")
	}
	// Bytes that changed are never written out, with an index or without.
	key := fmt.Sprintf("log/%020d", cat.segs[1].Base)
	good := l.get("d/" + key)
	bad := bytes.Clone(good)
	bad[len(bad)/2] ^= 1
	put(key, bad)
	for range 2 {
		var out bytes.Buffer
		if err := l.client("d").read(ctx, &out, StreamQuery{}); !errors.Is(err, errStreamBytes) || !bytes.HasPrefix(data, out.Bytes()) {
			t.Fatalf("%d bytes, %v", out.Len(), err)
		}
		if v, err := l.client("d").verify(ctx, true); err != nil || len(v.Problems) != 2 || v.Repaired != 0 { // the segment, and the pin that holds it
			t.Fatalf("%+v, %v", v, err)
		}
		l.do(http.MethodDelete, "d/"+keys[1], nil, nil)
	}
	put(key, good)
	put(keys[1], was[1])
	key = fmt.Sprintf("log/%020d", cat.end)
	good = l.get("d/" + key)
	bad = bytes.Clone(good)
	bad[len(bad)-2] ^= 1 // where no frame reaches
	put(key, bad)
	if err := l.client("d").read(ctx, io.Discard, StreamQuery{Pin: "all"}); !errors.Is(err, errStreamBytes) {
		t.Fatalf("a changed end of a pin: %v", err)
	}
	put(key, good)
	// A catalog that was written anew passes every check of its own, but not that of a digest kept elsewhere.
	raw := l.get("d/catalog")
	now, _ := parseStreamCatalog(raw)
	digest := now.pins[0].Digest
	forged := bytes.Replace(raw, []byte(now.segs[1].Index), []byte(now.segs[2].Index), 1)
	put("catalog", forged)
	if err := l.client("d").read(ctx, io.Discard, StreamQuery{Pin: "all", Digest: digest}); err == nil {
		t.Fatal("a changed catalog has the pin's digest")
	}
	for _, b := range [][]byte{raw[:len(raw)-1], append(bytes.Clone(raw), "{}\n"...), append(bytes.Clone(raw), "{\"later\":1}\n"...),
		append(bytes.Clone(raw), streamLine(streamRow{Segment: &now.segs[0]})...), nil} {
		if _, err := parseStreamCatalog(b); !errors.Is(err, errStreamCatalog) {
			t.Fatalf("a bad catalog: %v", err)
		}
	}
}

// An append whose body is as long as the chunk that it ends: the chunk begins in earlier pieces, so it is not the body, and
// must not get the body's digest. The default batch of `zeros3 append` is as long as the longest chunk; before DF177 such an
// object could not be read, and a restart cut the segment off there, with everything acknowledged after it.
func TestDF177ChunkAsLongAsBody(t *testing.T) {
	for _, first := range []int{1, 100, 70000, cdcMaxChunkSize - 1, cdcMaxChunkSize} {
		dir := t.TempDir()
		store, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		l := newDF143Lab(t, store)
		data := append(bytes.Repeat([]byte("b"), first), bytes.Repeat([]byte("a"), 2*cdcMaxChunkSize)...) // no cut but the forced ones
		for at := 0; at < len(data); {
			n := cdcMaxChunkSize
			if at == 0 {
				n = first
			}
			n = min(n, len(data)-at)
			if code, body, _ := l.appendAt("x", int64(at), data[at:at+n], nil); code != http.StatusOK {
				t.Fatal(code, body)
			}
			at += n
		}
		if !bytes.Equal(l.get("x"), data) {
			t.Fatalf("first %d: the object is not what was appended", first)
		}
		l.ts.Close()
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		if store, err = OpenStore(dir); err != nil {
			t.Fatal(err)
		}
		if vr, err := store.Verify(true); err != nil || !vr.OK() {
			t.Errorf("first %d: %+v, %v", first, vr, err)
		}
		store.Close()
	}
}

func TestDF177Ranges(t *testing.T) {
	l := newDF177Lab(t)
	rnd := rand.New(rand.NewSource(9))
	data := make([]byte, 700<<10)
	rnd.Read(data[:300<<10]) // the rest compresses
	if code, body, _ := l.do(http.MethodPut, "r", data, nil); code != http.StatusOK {
		t.Fatal(code, body)
	}
	ask := func(q url.Values) (int, []byte) {
		t.Helper()
		resp, b, err := l.cfg.signAndDo(context.Background(), http.MethodGet, zeros3RangesPath+"?"+q.Encode(), nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, b
	}
	for i := range 40 {
		var want []byte
		var parts []string
		for at := rnd.Intn(5000); at < len(data) && len(parts) < 60; {
			n := min(1+rnd.Intn(40000), len(data)-at)
			parts = append(parts, fmt.Sprintf("%d-%d", at, n))
			want = append(want, data[at:at+n]...)
			at += n + rnd.Intn(2)*rnd.Intn(30000)
		}
		q := url.Values{"bucket": {"b"}, "key": {"r"}, "r": {strings.Join(parts, ",")}}
		if i%2 == 1 {
			q.Set("deflate", "1")
		}
		code, got := ask(q)
		if i%2 == 1 {
			z, err := io.ReadAll(flate.NewReader(bytes.NewReader(got)))
			if err != nil {
				t.Fatal(err)
			}
			got = z
		}
		if code != http.StatusOK || !bytes.Equal(got, want) {
			t.Fatalf("%d ranges: %d, %d bytes, want %d", len(parts), code, len(got), len(want))
		}
	}
	size := strconv.Itoa(len(data))
	for r, want := range map[string]int{"": 400, "5": 400, "0-0": 400, "-5-3": 400, "9-3,5-1": 400, "0-9,5-9": 400, "0-9999999": 400, size + "-1": 400,
		"9223372036854775807-9223372036854775807": 400, strings.Repeat("0-1,", 3) + "1-1": 400, "0-" + size: 200} {
		if code, b := ask(url.Values{"bucket": {"b"}, "key": {"r"}, "r": {r}}); code != want {
			t.Errorf("%q: %d %.80s, want %d", r, code, b, want)
		}
	}
	var many []string
	for i := range maxObjectRanges + 1 {
		many = append(many, fmt.Sprintf("%d-1", 2*i))
	}
	for n, want := range map[int]int{maxObjectRanges: 200, maxObjectRanges + 1: 400} {
		if code, _ := ask(url.Values{"bucket": {"b"}, "key": {"r"}, "r": {strings.Join(many[:n], ",")}}); code != want {
			t.Errorf("%d ranges: %d", n, code)
		}
	}
	if code, _ := ask(url.Values{"bucket": {"b"}, "key": {"none"}, "r": {"0-1"}}); code != http.StatusNotFound {
		t.Error(code)
	}
	resp, err := l.ts.Client().Get(l.ts.URL + zeros3RangesPath + "?bucket=b&key=r&r=0-1")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("without a signature: %d", resp.StatusCode)
	}
}

// Maintenance, a restart and a snapshot see ordinary objects.
func TestDF177Lifecycle(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	ctx := context.Background()
	data := df177Lines(rand.New(rand.NewSource(10)), 6000)
	cfg := df177Config()
	cfg.Segment, cfg.Block, cfg.Batch = 64<<10, 8<<10, 8<<10
	cut := len(data)/2 + bytes.IndexByte(data[len(data)/2:], '\n') + 1
	l.add("m", data[:cut], cfg)
	pin, err := l.client("m").pin(ctx, "p", nil)
	if err != nil {
		t.Fatal(err)
	}
	l.add("m", data[cut:], cfg)
	if _, err := store.maintainPass(ctx, MaintOptions{GC: true, Repack: true, MaxLivePercent: 50, TargetBytes: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	l.check("m", data, 11, 6000)
	l.ts.Close()
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if store, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	l = &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	more := df177Lines(rand.New(rand.NewSource(12)), 2000)
	l.add("m", more, cfg)
	data = append(data, more...)
	l.check("m", data, 13, 6000)
	if got, _ := l.read("m", "", StreamQuery{Pin: "p", Digest: pin.Digest}); !bytes.Equal(got, data[:cut]) {
		t.Fatal("the pin changed")
	}
	l.verified("m", 0)
	res, err := store.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("%+v, %v", res, err)
	}
}
