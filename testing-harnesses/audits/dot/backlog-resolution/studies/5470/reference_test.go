package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

type historyReceipt5470 struct {
	Generation uint64 `json:"capture_gen"`
	Commitment string `json:"capture_commitment"`
	Captured   string `json:"captured"`
	Cut        string `json:"cut"`
	Query      string `json:"query"`
	Rows       int64  `json:"rows"`
}
type historyStage5470 struct {
	id, to string
	part   VectorPart
	bytes  int
}

func newHistoryStage5470(s *Store, to string, sch *TypedSchema) (*historyStage5470, error) {
	l := VectorLoad{To: to, Fixed: true, Replace: true, Op: "put", Source: "history-reference/" + newUUIDv7()}
	note, e := l.note()
	if e != nil {
		return nil, e
	}
	stage := newUUIDv7()
	if _, e = s.typedCreateAs(stage, sch, note); e != nil {
		return nil, e
	}
	return &historyStage5470{id: stage, to: to}, nil
}
func (t *historyStage5470) flush(s *Store) error {
	if len(t.part.Rows) == 0 {
		return nil
	}
	_, e := s.VectorLoadPart(t.id, &t.part)
	if e != nil {
		return e
	}
	t.part = VectorPart{At: t.part.At + int64(len(t.part.Rows))}
	t.bytes = 0
	return nil
}
func (t *historyStage5470) add(s *Store, b []byte) error {
	t.part.Rows = append(t.part.Rows, b)
	t.bytes += len(b)
	if len(t.part.Rows) >= 64 || t.bytes >= 16<<10 {
		return t.flush(s)
	}
	return nil
}

// Test-local materializer for one exact output schema. Stage both data and
// per-capture receipts, publish neither on an incomplete series.
func materialize5470(ctx context.Context, s *Store, req *SQLSeriesRequest, dataID, receiptID string) (SQLSeriesEnd, string, error) {
	var ds, rs TypedSchema
	if e := json.Unmarshal([]byte(`{"fields":[{"name":"capture_gen","type":"int64"},{"name":"ordinal","type":"int64"},{"name":"project","type":"text"},{"name":"n","type":"int64"},{"name":"total","type":"decimal(38,0)","nullable":true},{"name":"cut","type":"text"}],"key":["capture_gen","ordinal"]}`), &ds); e != nil {
		return SQLSeriesEnd{}, "", e
	}
	if e := json.Unmarshal([]byte(`{"fields":[{"name":"capture_gen","type":"int64"},{"name":"capture_commitment","type":"text"},{"name":"captured","type":"text"},{"name":"cut","type":"text"},{"name":"query","type":"text"},{"name":"rows","type":"int64"}],"key":["capture_gen"]}`), &rs); e != nil {
		return SQLSeriesEnd{}, "", e
	}
	d, e := newHistoryStage5470(s, dataID, &ds)
	if e != nil {
		return SQLSeriesEnd{}, "", e
	}
	defer s.RecordsDelete(d.id)
	receipt, e := newHistoryStage5470(s, receiptID, &rs)
	if e != nil {
		return SQLSeriesEnd{}, "", e
	}
	defer s.RecordsDelete(receipt.id)
	h := sha256.New()
	var current historyReceipt5470
	var ordinal int64
	result, e := s.SQLSeries(ctx, req, func(x *SQLSeriesHead) error {
		if len(x.Answer.Columns) != 3 || x.Answer.Columns[0].Name != "project" || x.Answer.Columns[1].Name != "n" || x.Answer.Columns[2].Name != "total" || x.Capture.Generation > math.MaxInt64 {
			return fmt.Errorf("reference output schema")
		}
		current = historyReceipt5470{Generation: x.Capture.Generation, Commitment: x.Capture.Commitment, Captured: x.Created.Format(time.RFC3339Nano), Cut: x.Answer.Cut, Query: x.Answer.Query}
		ordinal = 0
		return nil
	}, func(g uint64, b []byte) error {
		if g != current.Generation {
			return fmt.Errorf("wrong generation")
		}
		ordinal++
		var vals []json.RawMessage
		if e := json.Unmarshal(b, &vals); e != nil || len(vals) != 3 {
			return fmt.Errorf("wrong row")
		}
		wire, e := json.Marshal(map[string]any{"capture_gen": g, "ordinal": ordinal, "project": vals[0], "n": vals[1], "total": vals[2], "cut": current.Cut})
		if e != nil {
			return e
		}
		return d.add(s, wire)
	}, func(g uint64, end *SQLEnd) error {
		if g != current.Generation || end.Rows != ordinal {
			return fmt.Errorf("receipt mismatch")
		}
		current.Rows = ordinal
		wire, e := json.Marshal(current)
		if e != nil {
			return e
		}
		fmt.Fprintf(h, "%d:", len(wire))
		h.Write(wire)
		if e = receipt.add(s, wire); e != nil {
			return e
		}
		if e = d.flush(s); e != nil {
			return e
		}
		return receipt.flush(s)
	})
	if e != nil {
		return result, "", e
	}
	if e = d.flush(s); e != nil {
		return result, "", e
	}
	if e = receipt.flush(s); e != nil {
		return result, "", e
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	note, _ := json.Marshal(map[string]any{"kind": "capture-series-reference-1", "series": req.Capture, "data": dataID, "receipts": receiptID, "receipt_digest": digest, "cuts": result.Completed, "rows": result.Rows})
	text, _ := json.Marshal(string(note))
	q := TransactionRequest{Version: transactionVersionAPI}
	for _, st := range []*historyStage5470{d, receipt} {
		root, e := s.RecordsRootAt(st.id, 0)
		if e != nil {
			return result, "", e
		}
		q.Roots = append(q.Roots, TransactionRoot{Records: st.to, Create: true, From: &TransactionFrom{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, Note: text})
	}
	tr, e := s.Transact(ctx, q)
	if e != nil {
		return result, "", e
	}
	if len(tr.Roots) != 2 {
		return result, "", fmt.Errorf("two-root publication receipt")
	}
	return result, digest, nil
}
func TestNativeSeriesMaterialization5470(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5470"))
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

	const q = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) group by a.project order by a.project"
	var cuts []SQLSeriesCut
	expected := map[uint64][][]byte{}
	heads := map[uint64]SQLHead{}
	var rows int64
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
		rows += int64(len(w))
	}
	req := SQLSeriesRequest{Version: sqlVersion, Capture: series, Cuts: cuts, Query: SQLRequest{Version: sqlVersion, SQL: q}, Window: 2}
	data, receipts := newUUIDv7(), newUUIDv7()
	result, digest, e := materialize5470(ctx, s, &req, data, receipts)
	if e != nil || result.Completed != 6 || result.Rows != rows || len(digest) != 64 {
		t.Fatal("materialize", result, digest, e)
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
	dw := scan(data, "select capture_gen,ordinal,project,n,total,cut from a order by capture_gen,ordinal")
	if int64(len(dw)) != rows {
		t.Fatal("data count", len(dw), rows)
	}
	for _, b := range dw {
		var x []json.RawMessage
		if e = json.Unmarshal(b, &x); e != nil || len(x) != 6 {
			t.Fatal(e)
		}
		var g uint64
		var n int
		var cut string
		if e = json.Unmarshal(x[0], &g); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(x[1], &n); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(x[5], &cut); e != nil || cut != heads[g].Cut || n < 1 || n > len(expected[g]) {
			t.Fatal("data identity", g, n, cut, e)
		}
		w, _ := json.Marshal(x[2:5])
		if !bytes.Equal(w, expected[g][n-1]) {
			t.Fatal("data projection", string(w), string(expected[g][n-1]))
		}
	}
	rw := scan(receipts, "select capture_gen,capture_commitment,captured,cut,query,rows from a order by capture_gen")
	if len(rw) != 6 {
		t.Fatal("receipt count")
	}
	hh := sha256.New()
	for i, b := range rw {
		var x []json.RawMessage
		if e = json.Unmarshal(b, &x); e != nil || len(x) != 6 {
			t.Fatal(e)
		}
		c := caps[i]
		want := historyReceipt5470{Generation: c.Generation, Commitment: c.Commitment, Captured: c.Created.Format(time.RFC3339Nano), Cut: heads[c.Generation].Cut, Query: heads[c.Generation].Query, Rows: int64(len(expected[c.Generation]))}
		w, _ := json.Marshal([]any{want.Generation, want.Commitment, want.Captured, want.Cut, want.Query, want.Rows})
		if !bytes.Equal(b, w) {
			t.Fatal("receipt", string(b), string(w))
		}
		wire, _ := json.Marshal(want)
		fmt.Fprintf(hh, "%d:", len(wire))
		hh.Write(wire)
	}
	if fmt.Sprintf("%x", hh.Sum(nil)) != digest {
		t.Fatal("receipt digest")
	}
	empty := req
	empty.Query.SQL = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) where a.id<0 group by a.project order by a.project"
	ed, er := newUUIDv7(), newUUIDv7()
	if r, _, e := materialize5470(ctx, s, &empty, ed, er); e != nil || r.Completed != 6 || r.Rows != 0 {
		t.Fatal("empty receipt preservation", r, e)
	}
	if x := scan(ed, "select count(*) from a"); len(x) != 1 || string(x[0]) != "[0]" {
		t.Fatal("empty data", x)
	}
	if x := scan(er, "select count(*),sum(rows) from a"); len(x) != 1 || string(x[0]) != `[6,"0"]` {
		t.Fatal("zero cut receipts", x)
	}
	before, e := s.Records()
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(before)
	bad := req
	bad.Cuts = slices.Clone(cuts)
	bad.Cuts[5].Commitment = cuts[0].Commitment
	xd, xr := newUUIDv7(), newUUIDv7()
	if r, _, e := materialize5470(ctx, s, &bad, xd, xr); e == nil || r.Completed != 4 {
		t.Fatal("late failure", r, e)
	}
	for _, id := range []string{xd, xr} {
		if _, e = s.RecordsRootAt(id, 0); e == nil {
			t.Fatal("incomplete publication", id)
		}
	}
	// Both stages successfully prepared, but second destination is an existing
	// root and must refuse the one transaction without publishing the first.
	conflict := newUUIDv7()
	if r, _, e := materialize5470(ctx, s, &req, conflict, data); e == nil || r.Completed != 6 {
		t.Fatal("atomic conflict", r, e)
	}
	if _, e = s.RecordsRootAt(conflict, 0); e == nil {
		t.Fatal("first root leaked")
	}
	after, e := s.Records()
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(after)
	if !slices.Equal(before, after) {
		t.Fatal("stage leak", len(before), len(after))
	}
	t.Logf("data rows%d receipt cuts%d digest%s; zero-result cuts retained, incomplete/late transaction conflict leaves no output/stages", rows, len(rw), digest)
}
