package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNativeSQLSeriesInto5475(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5475"))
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

	const q = "select a.project,count(*) n,sum(a.v+b.v) total,date '2020-01-02' as day from a join b using(id) group by a.project order by a.project"
	var cuts []SQLSeriesCut
	expected := map[uint64][][]byte{}
	heads := map[uint64]SQLHead{}
	var total int64
	for _, c := range caps {
		cuts = append(cuts, SQLSeriesCut{c.Generation, c.Commitment})
		from := map[string]SQLFrom{}
		for _, m := range c.Members {
			from[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
		}
		h, w, e := ordinary5418(ctx, s, &SQLRequest{Version: sqlVersion, SQL: q, From: from})
		if e != nil {
			t.Fatal(e)
		}
		expected[c.Generation] = w
		heads[c.Generation] = h
		total += int64(len(w))
	}
	req := SQLSeriesRequest{Version: sqlVersion, Capture: series, Cuts: cuts, Query: SQLRequest{Version: sqlVersion, SQL: q}, Window: 2}
	published, e := s.SQLSeriesInto(ctx, &req)
	if e != nil || published.Cuts != 6 || published.Rows != total || len(published.ReceiptDigest) != 64 {
		t.Fatal("materialize", published, e)
	}
	scan := func(id, q string) [][]byte {
		t.Helper()
		r, e := s.RecordsRootAt(id, 0)
		if e != nil {
			t.Fatal(e)
		}
		_, w, e := ordinary5418(ctx, s, &SQLRequest{Version: sqlVersion, SQL: q, From: map[string]SQLFrom{"a": {Records: id, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}}})
		if e != nil {
			t.Fatal(e)
		}
		return w
	}
	for _, p := range []SQLPublished{published.Data, published.Receipts} {
		r, e := s.RecordsRootAt(p.Records, p.Generation)
		if e != nil || fmt.Sprintf("%x", r.Commitment()) != p.Commitment || !p.Created {
			t.Fatal("published identity", p, e)
		}
		var note struct {
			Format, Series, Data, Receipts string
			Digest                         string `json:"receipt_digest"`
			Cuts                           int
			Rows                           int64
		}
		if e = json.Unmarshal([]byte(r.Note), &note); e != nil || note.Format != "sql-series-receipts-1" || note.Series != series || note.Data != published.Data.Records || note.Receipts != published.Receipts.Records || note.Digest != published.ReceiptDigest || note.Cuts != 6 || note.Rows != total {
			t.Fatal("paired note", note, e, r.Note)
		}
	}
	dw := scan(published.Data.Records, "select _capture_gen,_capture_ordinal,_capture_cut,project,n,total,day from a order by _capture_gen,_capture_ordinal")
	if int64(len(dw)) != total {
		t.Fatal("data count")
	}
	for _, b := range dw {
		var x []json.RawMessage
		if e = json.Unmarshal(b, &x); e != nil || len(x) != 7 {
			t.Fatal(e)
		}
		g, e := strconv.ParseUint(strings.Trim(string(x[0]), "\""), 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		var n int
		var cut, day string
		if e = json.Unmarshal(x[1], &n); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(x[2], &cut); e != nil || cut != heads[g].Cut || n < 1 || n > len(expected[g]) {
			t.Fatal("row cut", g, n, cut, e)
		}
		if e = json.Unmarshal(x[6], &day); e != nil || day != "2020-01-02T00:00:00Z" {
			t.Fatal("date conversion", day, e)
		}
		var want []json.RawMessage
		if e = json.Unmarshal(expected[g][n-1], &want); e != nil {
			t.Fatal(e)
		}
		w, _ := json.Marshal(x[3:6])
		v, _ := json.Marshal(want[:3])
		if !bytes.Equal(w, v) {
			t.Fatal("data row", string(w), string(v))
		}
	}
	rw := scan(published.Receipts.Records, "select _capture_gen,_capture_commitment,_capture_at,_capture_cut,query,sources,rows from a order by _capture_gen")
	if len(rw) != 6 {
		t.Fatal("receipt rows")
	}
	hh := sha256.New()
	// An independent canonical receipt struct reproduces public digest semantics.
	type receipt struct {
		Generation uint64 `json:"_capture_gen"`
		Commitment string `json:"_capture_commitment"`
		Created    string `json:"_capture_at"`
		Cut        string `json:"_capture_cut"`
		Query      string `json:"query"`
		Sources    string `json:"sources"`
		Rows       int64  `json:"rows"`
	}
	for i, b := range rw {
		var x []json.RawMessage
		if e = json.Unmarshal(b, &x); e != nil || len(x) != 7 {
			t.Fatal(e)
		}
		c := caps[i]
		src, _ := json.Marshal(heads[c.Generation].From)
		want := receipt{c.Generation, c.Commitment, c.Created.Format(time.RFC3339Nano), heads[c.Generation].Cut, heads[c.Generation].Query, string(src), int64(len(expected[c.Generation]))}
		g, e := strconv.ParseUint(strings.Trim(string(x[0]), "\""), 10, 64)
		if e != nil || g != want.Generation {
			t.Fatal("gen", g, e)
		}
		v, _ := json.Marshal([]any{want.Commitment, want.Created, want.Cut, want.Query, want.Sources, want.Rows})
		got, _ := json.Marshal(x[1:])
		if !bytes.Equal(got, v) {
			t.Fatal("receipt identity", string(got), string(v))
		}
		wire, _ := json.Marshal(want)
		fmt.Fprintf(hh, "%d:", len(wire))
		hh.Write(wire)
	}
	if fmt.Sprintf("%x", hh.Sum(nil)) != published.ReceiptDigest {
		t.Fatal("ordered receipt digest")
	}
	empty := req
	empty.Query.SQL = "select a.project,count(*) n,sum(a.v+b.v) total,date '2020-01-02' as day from a join b using(id) where a.id<0 group by a.project order by a.project"
	zero, e := s.SQLSeriesInto(ctx, &empty)
	if e != nil || zero.Cuts != 6 || zero.Rows != 0 {
		t.Fatal("zero", zero, e)
	}
	if x := scan(zero.Data.Records, "select count(*) from a"); len(x) != 1 || string(x[0]) != "[0]" {
		t.Fatal("empty data")
	}
	if x := scan(zero.Receipts.Records, "select count(*),sum(rows) from a"); len(x) != 1 || string(x[0]) != `[6,"0"]` {
		t.Fatal("zero receipts")
	}
	before, e := s.Records()
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(before)
	bad := req
	bad.Cuts = slices.Clone(cuts)
	bad.Cuts[5].Commitment = cuts[0].Commitment
	if p, e := s.SQLSeriesInto(ctx, &bad); e == nil || p != nil {
		t.Fatal("incomplete publication", p, e)
	}
	for _, q := range []string{"select count(*) as _capture_gen from a", "select count(*) as same, sum(v) as same from a"} {
		bad = req
		bad.Query.SQL = q
		if p, e := s.SQLSeriesInto(ctx, &bad); e == nil || p != nil {
			t.Fatal("column collision", q, p, e)
		}
	}
	cancel, stop := context.WithCancel(ctx)
	stop()
	if p, e := s.SQLSeriesInto(cancel, &req); e == nil || p != nil {
		t.Fatal("cancel", p, e)
	}
	after, e := s.Records()
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(after)
	if !slices.Equal(before, after) {
		t.Fatal("cleanup leaked stages", len(before), len(after))
	}
	t.Logf("atomic native publication data rows%d cuts%d digest%s; typed date/receipt sources and zero-cut/failure cleanup exact", total, published.Cuts, published.ReceiptDigest)
}
