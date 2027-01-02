package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestNativeSQLCaptureSeriesMemo5480(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5461"))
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
	// Actual ordinary oracle for every generation, then native bounded series memo.
	var memoCuts []SQLSeriesCut
	for _, c := range caps {
		memoCuts = append(memoCuts, SQLSeriesCut{c.Generation, c.Commitment})
	}
	for _, tc := range []struct {
		name, query string
		memory      int64
		hits        int
		unordered   bool
	}{
		{"group", "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) group by a.project order by a.project", 0, 3, false},
		{"explicit-budget", "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) group by a.project order by a.project", 2 << 20, 0, false},
		{"complete-sort", "select id,project,v from a where id<16 order by id,project,v", 0, 3, false},
		{"empty", "select a.project,count(*) n from a where id<0 group by a.project order by a.project", 0, 3, false},
		{"oversized", "select id,project,v from a order by id,project,v", 0, 0, false},
		{"unordered", "select a.project,count(*) n from a group by a.project", 0, 0, true},
		{"limit", "select a.project,count(*) n from a group by a.project order by a.project limit 3", 0, 0, false},
	} {
		asks := SQLRequest{Version: sqlVersion, SQL: tc.query, Memory: tc.memory}
		expected := map[uint64][][]byte{}
		heads := map[uint64]SQLHead{}
		for _, c := range caps {
			ordinary := asks
			ordinary.From = map[string]SQLFrom{}
			for _, m := range c.Members {
				ordinary.From[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
			}
			h, w, e := ordinary5418(ctx, s, &ordinary)
			if e != nil {
				t.Fatal(tc.name, e)
			}
			expected[c.Generation] = w
			heads[c.Generation] = h
		}
		got := map[uint64][][]byte{}
		hits := 0
		count := 0
		reqMemo := SQLSeriesRequest{Version: sqlVersion, Capture: series, Cuts: memoCuts, Query: asks, Window: 2}
		r, e := s.SQLSeries(ctx, &reqMemo, func(h *SQLSeriesHead) error {
			want := heads[h.Capture.Generation]
			if h.Answer.Query != want.Query || h.Answer.Cut != want.Cut || !slices.Equal(h.Answer.From, want.From) || !slices.Equal(h.Answer.Columns, want.Columns) {
				return fmt.Errorf("cut metadata")
			}
			// Mutate callback-owned head after validation. Future cuts must stay exact.
			if len(h.Answer.From) > 0 {
				h.Answer.From[0].Name = "caller-mutated"
			}
			return nil
		}, func(g uint64, b []byte) error {
			got[g] = append(got[g], slices.Clone(b))
			if len(b) > 0 {
				b[0] = '!'
			} // cached input/output cannot alias callback scratch
			return nil
		}, func(g uint64, x *SQLEnd) error {
			var st sqlStats
			if e := json.Unmarshal(x.Stats, &st); e != nil {
				return e
			}
			if st.Plan != nil && st.Plan.How == "series-answer" {
				hits++
			}
			if tc.unordered {
				slices.SortFunc(got[g], bytes.Compare)
				slices.SortFunc(expected[g], bytes.Compare)
			}
			if x.Rows != int64(len(expected[g])) || !equal5418(got[g], expected[g]) {
				return fmt.Errorf("exact answer gen%d", g)
			}
			count += int(x.Rows)
			return nil
		})
		if e != nil || r.Completed != 6 || r.Rows != int64(count) || hits != tc.hits {
			t.Fatal(tc.name, r, hits, tc.hits, e)
		}
		t.Logf("memo case%s hits%d rows%d", tc.name, hits, count)
	}
	gens, e := s.FileTreeGenerations(series)
	if e != nil || len(gens) != len(caps) {
		t.Fatal("series generations", gens, e)
	}
	slices.Sort(gens)

	const q = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using (id) group by a.project order by a.project"
	query := SQLRequest{Version: sqlVersion, SQL: q, Memory: 2 << 20, Spill: 4 << 20}
	var cuts []SQLSeriesCut
	wanted := map[uint64][][]byte{}
	for _, c := range caps {
		cuts = append(cuts, SQLSeriesCut{c.Generation, c.Commitment})
		explicit := query
		explicit.From = map[string]SQLFrom{}
		for _, m := range c.Members {
			explicit.From[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
		}
		_, w, e := ordinary5418(ctx, s, &explicit)
		if e != nil {
			t.Fatal(e)
		}
		wanted[c.Generation] = w
	}
	req := SQLSeriesRequest{Version: sqlVersion, Capture: series, Cuts: slices.Clone(cuts), Query: query, Window: 6}
	saw := map[uint64][][]byte{}
	heads, ends := 0, 0
	var pr CapturePruned
	result, e := s.SQLSeries(ctx, &req, func(h *SQLSeriesHead) error {
		c := caps[heads]
		heads++
		if h.Capture != (SQLSeriesCut{c.Generation, c.Commitment}) || !h.Created.Equal(c.Created) || len(h.Answer.Columns) != 3 {
			return fmt.Errorf("wrong cut metadata")
		}
		if heads == 1 {
			var e error
			pr, e = s.CapturePrune(series, 2)
			if e != nil {
				return e
			}
			if pr.Captures != 0 || pr.Kept < 4 {
				return fmt.Errorf("held cuts not retained: %+v", pr)
			}
		}
		// Callback-visible data must not change native cut labels or totals.
		h.Capture.Generation = 999
		return nil
	}, func(g uint64, b []byte) error { saw[g] = append(saw[g], slices.Clone(b)); return nil }, func(g uint64, end *SQLEnd) error {
		ends++
		if end.Rows != int64(len(wanted[g])) || !equal5418(saw[g], wanted[g]) {
			return fmt.Errorf("exact rows gen%d", g)
		}
		end.Rows = 0
		return nil
	})
	var total int64
	for _, v := range wanted {
		total += int64(len(v))
	}
	if e != nil || result.Completed != 6 || result.Rows != total || heads != 6 || ends != 6 {
		t.Fatal("full window", result, e, heads, ends, total)
	}
	t.Logf("prepared all captures%d rows%d kept%d", result.Completed, result.Rows, pr.Kept)
	// Multi-window exact execution, caller mutates original request after first
	// callback; engine must use its snapshot of explicit cuts and query params.
	req.Window = 2
	req.Query.SQL = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) where a.id >= $1 group by a.project order by a.project"
	req.Query.Params = []json.RawMessage{json.RawMessage("0")}
	req.Query.From = map[string]SQLFrom{}
	saw = map[uint64][][]byte{}
	heads, ends = 0, 0
	result, e = s.SQLSeries(ctx, &req, func(h *SQLSeriesHead) error {
		if h.Capture != cuts[heads] {
			return fmt.Errorf("window labels")
		}
		heads++
		if heads == 1 {
			req.Capture = "other"
			req.Cuts[3].Commitment = cuts[0].Commitment
			req.Query.Params[0][0] = '9'
			req.Query.From["a"] = SQLFrom{Records: roots[1].ID}
		}
		return nil
	}, func(g uint64, b []byte) error { saw[g] = append(saw[g], slices.Clone(b)); return nil }, func(g uint64, x *SQLEnd) error {
		ends++
		if x.Rows != int64(len(wanted[g])) || !equal5418(saw[g], wanted[g]) {
			return fmt.Errorf("exact window rows")
		}
		return nil
	})
	if e != nil || result.Completed != 6 || result.Rows != total || heads != 6 || ends != 6 {
		t.Fatal("window request snapshot", result, heads, ends, e)
	}
	req = SQLSeriesRequest{Version: sqlVersion, Capture: series, Cuts: slices.Clone(cuts), Query: query, Window: 6}
	noopH := func(*SQLSeriesHead) error { heads++; return nil }
	noopR := func(uint64, []byte) error { return nil }
	noopE := func(uint64, *SQLEnd) error { return nil }
	heads = 0
	bad := req
	bad.Cuts = slices.Clone(req.Cuts)
	bad.Cuts[5].Commitment = cuts[0].Commitment
	if r, e := s.SQLSeries(ctx, &bad, noopH, noopR, noopE); e == nil || r.Completed != 0 || heads != 0 {
		t.Fatal("bad last digest", r, e, heads)
	}
	bad = req
	bad.Cuts = slices.Clone(cuts)
	bad.Cuts[5] = bad.Cuts[4]
	if r, e := s.SQLSeries(ctx, &bad, noopH, noopR, noopE); e == nil || r.Completed != 0 || heads != 0 {
		t.Fatal("duplicate cut", r, e, heads)
	}
	bad = req
	bad.Query.From = map[string]SQLFrom{"a": {Records: roots[0].ID}}
	if r, e := s.SQLSeries(ctx, &bad, noopH, noopR, noopE); e == nil || r.Completed != 0 || heads != 0 {
		t.Fatal("ambiguous source overrides", r, e, heads)
	}
	bad = req
	bad.Window = 65
	if _, e = s.SQLSeries(ctx, &bad, noopH, noopR, noopE); e == nil || heads != 0 {
		t.Fatal("window budget")
	}
	abort := errors.New("callback stop")
	if r, e := s.SQLSeries(ctx, &req, noopH, func(uint64, []byte) error { return abort }, noopE); !errors.Is(e, abort) || r.Completed != 0 {
		t.Fatal("partial callback", r, e)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if r, e := s.SQLSeries(cancelled, &req, noopH, noopR, noopE); !errors.Is(e, context.Canceled) || r.Completed != 0 {
		t.Fatal("cancel", r, e)
	}
	// A previous fully sealed window can survive a later removed capture. This
	// is explicit streaming-prefix semantics; never report the whole request.
	req.Window = 2
	heads = 0
	result, e = s.SQLSeries(ctx, &req, func(h *SQLSeriesHead) error {
		heads++
		if heads == 1 {
			var e error
			pr, e = s.CapturePrune(series, 2)
			if e != nil {
				return e
			}
			if pr.Captures != 2 || pr.Kept < 2 {
				return fmt.Errorf("window prune %+v", pr)
			}
		}
		return nil
	}, noopR, noopE)
	if e == nil || result.Completed != 2 || heads != 2 {
		t.Fatal("partial window receipt", result, heads, e)
	}
	pr, e = s.CapturePrune(series, 2)
	if e != nil || pr.Captures != 2 {
		t.Fatal("released older pins", pr, e)
	}
	req.Cuts = cuts[4:]
	heads = 0
	if r, e := s.SQLSeries(ctx, &req, noopH, noopR, noopE); e != nil || r.Completed != 2 || heads != 2 {
		t.Fatal("retained suffix", r, e)
	}
	t.Log("windowed exact, source/request mutation isolation, complete-prefix failure, retention and callback/cancel exact")
}
