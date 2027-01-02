package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type pinnedCapture5454 struct {
	generation uint64
	commitment string
	created    time.Time
}
type cut5454 struct {
	pin     pinnedCapture5454
	capture *FileTreeReader
	ask     *sqlQuestion
}

// This is a test reference for the finite exact-generation selection interface.
// All plans/source roots and capture records remain pinned until stream end.
// The cap is a reference planning bound, not an engine/API limit recommendation.
func pinnedSeries5454(ctx context.Context, s *Store, series string, pins []pinnedCapture5454, req SQLRequest, head func(pinnedCapture5454, SQLHead) error, row func(uint64, []byte) error, end func(uint64, int64) error) (completed int, err error) {
	if len(pins) == 0 || len(pins) > 32 || req.Capture != "" || req.Generation != 0 || req.Cut != "" || len(req.From) != 0 || req.Into != nil || req.Explain {
		return 0, fmt.Errorf("invalid explicit series request")
	}
	var held []cut5454
	defer func() {
		for _, c := range held {
			if c.ask != nil {
				c.ask.held.release()
			}
			c.capture.Close()
		}
	}()
	for i, pin := range pins {
		if err = ctx.Err(); err != nil {
			return
		}
		if pin.generation == 0 || i > 0 && pin.generation <= pins[i-1].generation || len(pin.commitment) != 64 {
			return 0, fmt.Errorf("invalid cut selection")
		}
		rd, e := s.FileTreeOpenReader(series, pin.generation)
		if e != nil {
			return 0, e
		}
		held = append(held, cut5454{pin: pin, capture: rd})
		r, e := captureRecordOf(rd)
		if e != nil {
			return 0, e
		}
		if hex.EncodeToString(rd.root.commit[:]) != pin.commitment || !r.Created.Equal(pin.created) {
			return 0, fmt.Errorf("capture identity changed")
		}
		q := req
		q.From = map[string]SQLFrom{}
		for _, m := range r.Members {
			x := SQLFrom{Generation: m.Generation, Commitment: m.Commitment}
			switch m.Kind {
			case "records":
				x.Records = m.ID
			case "tree":
				x.Table = m.ID
			default:
				continue
			}
			q.From[m.Name] = x
		}
		ask, e := s.sqlAsk(ctx, &q)
		if e != nil {
			return 0, e
		}
		held[len(held)-1].ask = ask
		for _, f := range ask.head.From {
			j := slices.IndexFunc(r.Members, func(m CaptureMember) bool { return m.Name == f.Name })
			if j < 0 || r.Members[j].ID != f.ID || r.Members[j].Generation != f.Generation || r.Members[j].Commitment != f.Commitment {
				return 0, fmt.Errorf("not a captured source")
			}
		}
		if i > 0 && !slices.Equal(held[0].ask.head.Columns, ask.head.Columns) {
			return 0, fmt.Errorf("incompatible output schema")
		}
	}
	for _, c := range held {
		if err = ctx.Err(); err != nil {
			return
		}
		if err = head(c.pin, c.ask.head); err != nil {
			return
		}
		var n int64
		var b []byte
		_, err = s.sqlRun(ctx, &req, c.ask, func(v []TypedValue) error {
			if e := ctx.Err(); e != nil {
				return e
			}
			b = append(b[:0], '[')
			for i := range v {
				if i > 0 {
					b = append(b, ',')
				}
				b = sqlAppend(b, c.ask.b.cols[c.ask.plan.out[i]].typ, &v[i])
			}
			n++
			return row(c.pin.generation, append(b, ']'))
		})
		if err != nil {
			return
		}
		if err = end(c.pin.generation, n); err != nil {
			return
		}
		completed++
	}
	return
}
func TestNativePinnedCaptureSeries5454(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5454"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type raw struct {
		Project string
		V       int64
	}
	var records []raw
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x raw
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		records = append(records, x)
	}
	if e = sc.Err(); e != nil || len(records) != 21559 {
		t.Fatal("source", len(records), e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	roots := make([]*RecordsRoot, 2)
	op := func(id, at int, kind string) json.RawMessage {
		x := records[at]
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": x.Project, "v": x.V}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for k := range roots {
		r, e := s.TypedCreate(&schema, fmt.Sprintf("capture-history-%d", k))
		if e != nil {
			t.Fatal(e)
		}
		roots[k] = r
		for i := 0; i < 4096; i += 256 {
			q := &TypedBatch{}
			for j := i; j < i+256; j++ {
				q.Raw = append(q.Raw, op(j, k*4096+j, "insert"))
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
	}
	ctx := context.Background()
	series := newUUIDv7()
	var caps []*CaptureResult
	members := []CaptureMember{{Name: "a", Kind: "records", ID: roots[0].ID}, {Name: "b", Kind: "records", ID: roots[1].ID}}
	for epoch := 0; epoch < 6; epoch++ {
		if epoch == 2 || epoch == 4 {
			q := TransactionRequest{Version: transactionVersionAPI}
			for k, r := range roots {
				head, e := s.RecordsRootAt(r.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
				b := &TypedBatch{}
				for j := 0; j < 32; j++ {
					id := j + (epoch-2)*64
					b.Raw = append(b.Raw, op(id, 8192+k*2048+epoch*64+j, "put"))
				}
				q.Roots = append(q.Roots, TransactionRoot{Records: r.ID, Expect: head.Gen, Typed: b})
			}
			if _, e = s.Transact(ctx, q); e != nil {
				t.Fatal("atomic mutation", e)
			}
		}
		req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: epoch == 0, Name: "history-query", Members: members}
		cap, e := s.CaptureTake(req, nil)
		if e != nil {
			t.Fatal("capture", epoch, e)
		}
		if cap.Generation != uint64(epoch+1) || len(cap.Members) != 2 {
			t.Fatal("capture generation", cap.Generation)
		}
		caps = append(caps, cap)
	}
	gens, e := s.FileTreeGenerations(series)
	if e != nil || len(gens) != len(caps) {
		t.Fatal("series generations", gens, e)
	}
	slices.Sort(gens)

	const q = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using (id) group by a.project order by a.project"
	req := SQLRequest{Version: sqlVersion, SQL: q, Memory: 2 << 20, Spill: 4 << 20}
	wanted := make(map[uint64][][]byte)
	var pins []pinnedCapture5454
	for _, c := range caps {
		pins = append(pins, pinnedCapture5454{c.Generation, c.Commitment, c.Created})
		from := map[string]SQLFrom{}
		for _, m := range c.Members {
			from[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
		}
		oracle := req
		oracle.From = from
		h, w, e := ordinary5418(ctx, s, &oracle)
		if e != nil || len(h.Columns) != 3 {
			t.Fatal("oracle", e)
		}
		wanted[c.Generation] = w
	}
	saw := map[uint64][][]byte{}
	var heads, ends int
	var kept CapturePruned
	n, e := pinnedSeries5454(ctx, s, series, pins, req, func(p pinnedCapture5454, h SQLHead) error {
		heads++
		if heads == 1 {
			// Prune after *all* 6 plans have been prepared, while future cuts have not emitted.
			var err error
			kept, err = s.CapturePrune(series, 2)
			if err != nil {
				return err
			}
			if kept.Kept < 4 || kept.Captures != 0 {
				return fmt.Errorf("did not retain prepared cuts: %+v", kept)
			}
		}
		if p != pins[heads-1] || len(h.Columns) != 3 {
			return fmt.Errorf("identity")
		}
		return nil
	}, func(g uint64, b []byte) error { saw[g] = append(saw[g], slices.Clone(b)); return nil }, func(g uint64, n int64) error {
		ends++
		if n != int64(len(wanted[g])) || !equal5418(wanted[g], saw[g]) {
			return fmt.Errorf("rows gen%d", g)
		}
		return nil
	})
	if e != nil || n != 6 || heads != 6 || ends != 6 {
		t.Fatal("pinned stream", n, heads, ends, e)
	}
	t.Logf("pinned captures%d kept during read%d exact generation ends%d", n, kept.Kept, ends)
	noopH := func(p pinnedCapture5454, h SQLHead) error { heads++; return nil }
	noopR := func(uint64, []byte) error { return nil }
	noopE := func(uint64, int64) error { return nil }
	bad := slices.Clone(pins)
	bad[5].commitment = bad[0].commitment
	if _, e = pinnedSeries5454(ctx, s, series, bad, req, noopH, noopR, noopE); e == nil || heads != 6 {
		t.Fatal("wrong later digest emitted", e, heads)
	}
	bad = slices.Clone(pins)
	bad[5].created = bad[5].created.Add(time.Second)
	if _, e = pinnedSeries5454(ctx, s, series, bad, req, noopH, noopR, noopE); e == nil || heads != 6 {
		t.Fatal("wrong later timestamp emitted", e, heads)
	}
	bad = slices.Clone(pins)
	bad[5] = bad[4]
	if _, e = pinnedSeries5454(ctx, s, series, bad, req, noopH, noopR, noopE); e == nil || heads != 6 {
		t.Fatal("duplicate emitted", e, heads)
	}
	stopErr := errors.New("caller stopped")
	if n, e = pinnedSeries5454(ctx, s, series, pins, req, noopH, func(uint64, []byte) error { return stopErr }, noopE); !errors.Is(e, stopErr) || n != 0 {
		t.Fatal("partial end", n, e)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if n, e = pinnedSeries5454(cancelled, s, series, pins, req, noopH, noopR, noopE); !errors.Is(e, context.Canceled) || n != 0 {
		t.Fatal("cancel", n, e)
	}
	// All reader leases must have been released even after the failed preflight and partial output.
	pr, e := s.CapturePrune(series, 2)
	if e != nil || pr.Captures != 4 {
		t.Fatal("released prune", pr, e)
	}
	heads = 0
	if n, e = pinnedSeries5454(ctx, s, series, pins, req, noopH, noopR, noopE); e == nil || n != 0 || heads != 0 {
		t.Fatal("pruned prefix", n, heads, e)
	}
	if n, e = pinnedSeries5454(ctx, s, series, pins[4:], req, noopH, noopR, noopE); e != nil || n != 2 || heads != 2 {
		t.Fatal("retained suffix", n, heads, e)
	}
	t.Logf("released prune%d retained suffix%d refusal/cancel/partial callback controls exact", pr.Captures, n)
}
