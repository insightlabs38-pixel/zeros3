//go:build df226lab

package main

// DF226 lab: what a consumer pays to go on where it was, against reading the stream again from its start or from a
// time; on a local store and on one whose packs are on a remote behind a modeled link; what acknowledgements and holds
// cost. go test -tags df226lab -run '^TestDF226Lab$' -v -timeout 1h .   (DF226_LAB_OUT=file appends JSON lines;
// DF226_LAB_GITLOG=file is the authentic workload, made by code/gitlog.sh)

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

type df226Served struct {
	dir   string
	store *Store
	l     *df177Lab
	link  *df167Link
	reqs  atomic.Int64
}

// df226Delay relays to the link after a fixed delay per request, as a far remote would answer.
type df226Delay struct {
	next  http.Handler
	delay time.Duration
	reqs  *atomic.Int64
}

func (d df226Delay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.reqs.Add(1)
	time.Sleep(d.delay)
	d.next.ServeHTTP(w, r)
}

func df226Serve(t *testing.T, dir string, far time.Duration) (*df177Lab, func()) {
	store, err := OpenStore(dir)
	mustOK(t, err)
	l := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	var relay *httptest.Server
	if far > 0 { // the consumer is far from the server: every request waits so long first
		relay = httptest.NewServer(df226Delay{l.srv, far, new(atomic.Int64)})
		l.cfg.Endpoint = relay.URL
	}
	return l, func() {
		if relay != nil {
			relay.Close()
		}
		l.ts.Close()
		mustOK(t, store.Close())
		closeRemoteStore(dir)
	}
}

func df226Lines(t *testing.T) (map[string][]byte, map[string]streamRule) {
	data, rules := map[string][]byte{}, map[string]streamRule{}
	if p := os.Getenv("DF226_LAB_GITLOG"); p != "" {
		b, err := os.ReadFile(p)
		mustOK(t, err)
		data["gitlog"], rules["gitlog"] = b, streamRule{Match: `^(?P<time>\d{9,}) (?P<series>\S+) `, TimeFormat: "unix"}
	}
	data["synthetic"], rules["synthetic"] = df177Lines(rand.New(rand.NewSource(2260)), 120000), df177Rule
	return data, rules
}

type df226Row struct {
	Workload, Tier, Arm string
	Round               int
	Lag                 float64 // share of the stream not taken yet
	StreamBytes, From   int64
	Requests            int64
	CatalogBytes        int64
	IndexBytes          int64
	DataBytes           int64
	ProofBytes          int64
	OutBytes            int64
	Remote              int64 `json:",omitempty"` // bytes the remote sent
	RemoteRequests      int64 `json:",omitempty"`
	FirstMs, TotalMs    float64
	Missing, Repeated   int `json:",omitempty"` // lines, against the exact suffix
	Exact               bool
}

func TestDF226Lab(t *testing.T) {
	var out io.Writer = io.Discard
	if p := os.Getenv("DF226_LAB_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		mustOK(t, err)
		defer f.Close()
		out = f
	}
	emit := func(v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(out, "%s\n", b)
		t.Logf("%s", b)
	}
	oldTarget, oldSeal := segTargetBytes, segMinSealBytes
	segTargetBytes, segMinSealBytes = 1<<20, 1
	t.Cleanup(func() { segTargetBytes, segMinSealBytes = oldTarget, oldSeal })
	data, rules := df226Lines(t)
	for _, name := range []string{"gitlog", "synthetic"} {
		lines, ok := data[name]
		if !ok {
			continue
		}
		cfg := StreamAppendConfig{Rule: rules[name], Segment: 4 << 20, Block: 64 << 10, Batch: 256 << 10, At: -1}
		at := func(f float64) int64 {
			n := int(float64(len(lines)) * f)
			return int64(n + bytes.IndexByte(lines[n:], '\n') + 1)
		}
		// Receipts at 50% and 90% of the stream, taken by a consumer that read up to there.
		for _, tier := range []string{"local", "remote", "far"} {
			far := time.Duration(0)
			if tier == "far" {
				far = 10 * time.Millisecond
			}
			dir := t.TempDir()
			l, stop := df226Serve(t, dir, 0)
			var receipts []*StreamCursor
			var places []int64
			for _, f := range []float64{0.5, 0.9} {
				end, have := at(f), int64(0)
				if len(receipts) > 0 {
					have = l.end("s")
				}
				l.add("s", lines[have:end], cfg)
				k := l.consumer("s", fmt.Sprintf("c%d", int(f*100)))
				k.every = 4 << 20
				k.noFile = true
				_, err := k.run(0)
				mustOK(t, err)
				receipts, places = append(receipts, &k.results[0].Cursor), append(places, end)
			}
			l.add("s", lines[l.end("s"):], cfg)
			stop()
			var link *df167Link
			var remoteReqs atomic.Int64
			if tier == "remote" {
				_, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, err)
				r := newDF22Remote(t)
				link = &df167Link{upstream: r.url}
				srv := httptest.NewServer(df226Delay{link, 10 * time.Millisecond, &remoteReqs})
				t.Cleanup(srv.Close)
				mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: r.bucket, Prefix: "lab", Region: "us-east-1"}))
				s := df167Open(t, dir)
				rep, err := s.remoteOffload(df167Opt())
				mustOK(t, err)
				emit(map[string]any{"workload": name, "offload_packs": rep.Packs, "offload_bytes": rep.PackBytes, "kept_metadata_packs": rep.KeptMetadata, "stream_bytes": len(lines)})
				mustOK(t, s.Close())
				closeRemoteStore(dir)
			}
			for round := range 3 {
				for i, cur := range receipts {
					for _, arm := range []string{"resume", "replay", "time", "resume"} { // A, B, C, A: A/A in each round
						l, stop := df226Serve(t, dir, far) // a fresh server: no page held over from the last arm
						row := df226Arm(t, l, name, tier, arm, lines, cur, places[i], rules[name])
						row.Round, row.Lag = round, 1-float64(places[i])/float64(len(lines))
						if link != nil {
							row.Remote, row.RemoteRequests = link.got.Swap(0), remoteReqs.Swap(0)
						}
						emit(row)
						stop()
					}
				}
			}
			if tier == "local" {
				df226Acks(t, dir, name, lines, emit)
			}
		}
	}
}

// df226Arm reads what the consumer at cur has not taken, one way.
func df226Arm(t *testing.T, l *df177Lab, name, tier, arm string, lines []byte, cur *StreamCursor, place int64, rule streamRule) df226Row {
	row := df226Row{Workload: name, Tier: tier, Arm: arm, StreamBytes: int64(len(lines)), From: place}
	c := l.client("s")
	var got bytes.Buffer
	first := time.Duration(0)
	start := time.Now()
	w := &streamCounter{w: &got, first: func() { first = time.Since(start) }}
	want := lines[place:]
	switch arm {
	case "resume":
		dir := t.TempDir()
		mustOK(t, os.WriteFile(filepath.Join(dir, "r"), streamLine(cur), 0o644))
		res, err := c.consume(context.Background(), StreamConsume{Receipt: filepath.Join(dir, "r"), Out: w, NoCommit: true, Every: 4 << 20})
		mustOK(t, err)
		row.Exact = bytes.Equal(got.Bytes(), want) && res.Cursor.Offset == int64(len(lines))
	case "replay": // read everything and drop what was taken: exact, for all of it
		skip := &df226Skip{w: w, n: place}
		mustOK(t, c.read(context.Background(), skip, StreamQuery{}))
		row.Exact = bytes.Equal(got.Bytes(), want)
	case "time": // from the time of the last record taken: what a consumer without offsets can say
		mark := df177Mark(lines[:place])
		m := regexp.MustCompile(`^(\d+) `).FindSubmatch(mark)
		v, _ := strconv.ParseInt(string(m[1]), 10, 64)
		q := StreamQuery{}
		from, ok := streamTime(m[1], rule.TimeFormat)
		if !ok {
			from = v
		}
		q.From = &from
		mustOK(t, c.read(context.Background(), w, q))
		row.Missing, row.Repeated = df226Diff(want, got.Bytes())
		row.Exact = row.Missing == 0 && row.Repeated == 0
	}
	row.TotalMs, row.FirstMs = float64(time.Since(start).Microseconds())/1000, float64(first.Microseconds())/1000
	s := c.stats
	row.Requests, row.CatalogBytes, row.IndexBytes, row.DataBytes, row.ProofBytes, row.OutBytes = s.Requests, s.CatalogBytes, s.IndexBytes, s.DataBytes, s.ProofBytes, int64(got.Len())
	return row
}

type df226Skip struct {
	w io.Writer
	n int64
}

func (s *df226Skip) Write(b []byte) (int, error) {
	k := len(b)
	if s.n > 0 {
		d := min(int64(len(b)), s.n)
		s.n -= d
		b = b[d:]
	}
	if len(b) > 0 {
		if _, err := s.w.Write(b); err != nil {
			return 0, err
		}
	}
	return k, nil
}

// df226Diff counts lines of want that got lacks, and lines of got beyond want's.
func df226Diff(want, got []byte) (missing, repeated int) {
	n := map[string]int{}
	for _, l := range bytes.SplitAfter(want, []byte("\n")) {
		n[string(l)]++
	}
	for _, l := range bytes.SplitAfter(got, []byte("\n")) {
		n[string(l)]--
	}
	for _, v := range n {
		if v > 0 {
			missing += v
		} else {
			repeated -= v
		}
	}
	return missing, repeated
}

// df226Acks: one consumer takes the whole stream while it is held, acknowledging every 4 MiB; what that costs the server
// and the catalog, and what retention can drop while it is held, and once its lease has ended.
func df226Acks(t *testing.T, dir, name string, lines []byte, emit func(any)) {
	l, stop := df226Serve(t, dir, 0)
	defer stop()
	ctx := context.Background()
	before, _ := l.client("s").catalog(ctx)
	clock := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	now := func() time.Time { return clock }
	plain := l.client("s")
	mustOK(t, plain.read(ctx, io.Discard, StreamQuery{}))
	for _, every := range []int64{4 << 20, 256 << 10} {
		k := l.consumer("s", fmt.Sprintf("acks%d", every))
		k.every, k.hold, k.now, k.noFile = every, time.Hour, now, true
		k.cut = &df226Cut{next: http.DefaultTransport}
		start := time.Now()
		res, err := k.run(0)
		mustOK(t, err)
		after, _ := l.client("s").catalog(ctx)
		emit(map[string]any{"workload": name, "acks_every": every, "acks": res.Acks, "requests": res.Stats.Requests, "read_requests": plain.stats.Requests,
			"server_requests": k.cut.n.Load(), "catalog_bytes_added": after.size - before.size, "ms": time.Since(start).Milliseconds(), "exact": bytes.Equal(k.outs[0], lines)})
		before = after
	}
	// A consumer that took 10% and stopped holds the rest: retention keeps it; an hour later, it does not.
	tenth := df226SegmentEnd(before, int64(len(lines)/10))
	hc := l.client("s")
	hc.now = now
	_, err := hc.hold(ctx, "behind", tenth, clock.Add(time.Hour), clock)
	mustOK(t, err)
	cur := &StreamCursor{StreamPoint: StreamPoint{Offset: tenth}}
	for _, n := range []string{"acks4194304", "acks262144"} {
		_, err := l.client("s").release(ctx, n)
		mustOK(t, err)
	}
	r := l.client("s")
	r.now = now
	dry, err := r.retain(ctx, nil, 0, true)
	mustOK(t, err)
	clock = clock.Add(2 * time.Hour)
	later, err := r.retain(ctx, nil, 0, true)
	mustOK(t, err)
	emit(map[string]any{"workload": name, "held_from": cur.Offset, "while_held_drops": dry.Bytes, "held_by": dry.HeldBy, "after_lease_drops": later.Bytes, "expired": later.Expired, "stream_bytes": len(lines)})
}

// df226SegmentEnd is the end of the first closed segment at or after at.
func df226SegmentEnd(cat *streamCatalog, at int64) int64 {
	for _, s := range cat.segs {
		if s.Base+s.Size >= at {
			return s.Base + s.Size
		}
	}
	return cat.end
}
