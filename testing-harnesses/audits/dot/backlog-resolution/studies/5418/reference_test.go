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
	"testing"
	"time"
)

type answer5418 struct {
	rows   [][]byte
	digest [32]byte
	bytes  int
}
type cache5418 struct {
	entries     map[[32]byte]answer5418
	used, limit int
}

func answerDigest5418(rows [][]byte) [32]byte {
	h := sha256.New()
	for _, r := range rows {
		fmt.Fprintf(h, "%d:", len(r))
		h.Write(r)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// A local reference only: native sqlAsk still validates and leases every source.
// No execution statistics are reused, no HTTP handler, no publisher.
func (c *cache5418) ask(ctx context.Context, s *Store, req *SQLRequest, eligible bool) (head SQLHead, rows [][]byte, hit bool, err error) {
	if req.Into != nil || req.Explain || req.Memory != 0 || req.Spill != 0 {
		return head, nil, false, fmt.Errorf("reference is default-budget read-only")
	}
	if e := ctx.Err(); e != nil {
		return head, nil, false, e
	}
	x, e := s.sqlAsk(ctx, req)
	if e != nil {
		return head, nil, false, e
	}
	defer x.held.release()
	head = x.head
	fields := map[string][]tqField{}
	for n, f := range req.From {
		if len(f.Fields) > 0 {
			fields[n] = f.Fields
		}
	}
	wire, e := json.Marshal(struct {
		Version    int
		Cut, Query string
		From       []SQLSource
		Columns    []SQLColumn
		Fields     map[string][]tqField
	}{req.Version, head.Cut, head.Query, head.From, head.Columns, fields})
	if e != nil {
		return head, nil, false, e
	}
	key := sha256.Sum256(wire)
	if a, ok := c.entries[key]; eligible && ok {
		if answerDigest5418(a.rows) != a.digest {
			return head, nil, false, fmt.Errorf("cached answer integrity")
		}
		for _, r := range a.rows {
			rows = append(rows, bytes.Clone(r))
		}
		return head, rows, true, nil
	}
	total := 256
	_, e = s.sqlRun(ctx, req, x, func(v []TypedValue) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		b := []byte{'['}
		for i := range v {
			if i > 0 {
				b = append(b, ',')
			}
			b = sqlAppend(b, x.b.cols[x.plan.out[i]].typ, &v[i])
		}
		b = append(b, ']')
		rows = append(rows, b)
		total += len(b) + 64
		return nil
	})
	if e != nil {
		return head, nil, false, e
	}
	if eligible && total <= c.limit-c.used {
		a := answer5418{bytes: total, digest: answerDigest5418(rows)}
		for _, r := range rows {
			a.rows = append(a.rows, bytes.Clone(r))
		}
		c.entries[key] = a
		c.used += total
	}
	return head, rows, false, nil
}
func ordinary5418(ctx context.Context, s *Store, r *SQLRequest) (head SQLHead, rows [][]byte, err error) {
	_, err = s.SQL(ctx, r, func(h *SQLHead) error { head = *h; return nil }, func(b []byte) error { rows = append(rows, bytes.Clone(b)); return nil })
	return
}
func equal5418(a, b [][]byte) bool { return slices.EqualFunc(a, b, bytes.Equal) }
func TestNativePinnedAnswerCache5418(t *testing.T) {
	src, e := os.Open(os.Getenv("ZS_PYPI5418"))
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	gz, e := gzip.NewReader(src)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type raw struct {
		Project string `json:"project"`
		T, V    int64
	}
	var events []raw
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v raw
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		events = append(events, v)
	}
	if e = sc.Err(); e != nil || len(events) != 21559 {
		t.Fatal("fixture", len(events), e)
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
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "answer-cache-reference")
	if e != nil {
		t.Fatal(e)
	}
	commit := func(id string, start, n int, replace bool) {
		t.Helper()
		b := &TypedBatch{}
		for i := start; i < start+n; i++ {
			ev := events[i]
			j := i
			op := "insert"
			if replace {
				j = i - start
				op = "put"
			}
			raw, e := json.Marshal(map[string]any{"op": op, "row": map[string]any{"id": j, "project": ev.Project, "t": ev.T, "v": ev.V}})
			if e != nil {
				t.Fatal(e)
			}
			b.Raw = append(b.Raw, raw)
		}
		if _, e := s.TypedCommit(id, b); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 8192; i += 256 {
		commit(r.ID, i, 256, false)
	}
	base, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	c := &cache5418{entries: map[[32]byte]answer5418{}, limit: 64 << 10}
	from := map[string]SQLFrom{"a": {Records: r.ID}}
	qs := []SQLRequest{
		{Version: sqlVersion, SQL: "select count(*), sum(v), min(t), max(t) from a", From: from},
		{Version: sqlVersion, SQL: "select project,count(*) n,sum(v) total from a group by project order by n desc,project limit 16", From: from},
		{Version: sqlVersion, SQL: "select project,count(*) n from a where id < $1 group by project order by n desc,project limit 20", Params: []json.RawMessage{json.RawMessage("2048")}, From: from},
		{Version: sqlVersion, SQL: "select a.project, count(*) n from a join a b using (id) where a.v = b.v group by a.project order by n desc,a.project limit 12", From: from},
	}
	var before [][]byte
	var totalNative, totalHit time.Duration
	for i := range qs {
		q := &qs[i]
		st := time.Now()
		h, w, e := ordinary5418(ctx, s, q)
		totalNative += time.Since(st)
		if e != nil {
			t.Fatal("ordinary", i, e)
		}
		x, g, hit, e := c.ask(ctx, s, q, true)
		if e != nil || hit || x.Cut != h.Cut || x.Query != h.Query || !equal5418(g, w) {
			t.Fatal("cold", i, hit, e)
		}
		for j := 0; j < 4; j++ {
			st = time.Now()
			x, g, hit, e = c.ask(ctx, s, q, true)
			totalHit += time.Since(st)
			if e != nil || !hit || x.Cut != h.Cut || x.Query != h.Query || !equal5418(g, w) {
				t.Fatal("hit", i, j, e)
			}
		}
		if i == 0 {
			before = w
		}
	}
	old := qs[0]
	old.From = map[string]SQLFrom{"a": {Records: r.ID, Generation: base.Gen, Commitment: fmt.Sprintf("%x", base.Commitment())}}
	commit(r.ID, 8192, 64, true)
	now, after, hit, e := c.ask(ctx, s, &qs[0], true)
	if e != nil || hit || equal5418(before, after) {
		t.Fatal("new generation", hit, e)
	}
	h, g, hit, e := c.ask(ctx, s, &old, true)
	if e != nil || !hit || h.Cut == now.Cut || !equal5418(g, before) {
		t.Fatal("pinned", hit, e)
	}
	changed := qs[2]
	changed.Params = []json.RawMessage{json.RawMessage("1024")}
	_, w, hit, e := c.ask(ctx, s, &changed, true)
	if e != nil || hit {
		t.Fatal("new parameters", e)
	}
	_, o, e := ordinary5418(ctx, s, &changed)
	if e != nil || !equal5418(w, o) {
		t.Fatal("parameter oracle", e)
	}
	wrong := old
	wrong.Cut = now.Cut
	if _, _, hit, e := c.ask(ctx, s, &wrong, true); e == nil || hit {
		t.Fatal("cut refusal")
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, _, hit, e := c.ask(cancelled, s, &old, true); e == nil || hit {
		t.Fatal("canceled hit")
	}
	limited := &cache5418{entries: map[[32]byte]answer5418{}, limit: 1}
	for i := 0; i < 2; i++ {
		_, g, hit, e := limited.ask(ctx, s, &old, true)
		if e != nil || hit || !equal5418(g, before) || limited.used != 0 {
			t.Fatal("capacity", e)
		}
	}
	t.Logf("realRows8192 mutated64 cachedEntries%d cacheCharged%d nativeMean%s hitMean%s historicalExacttrue cutParamCancelCapacitytrue", len(c.entries), c.used, totalNative/4, totalHit/16)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	_, g, hit, e = c.ask(ctx, s, &old, true)
	if e != nil || !hit || !equal5418(g, before) {
		t.Fatal("reopen exact pinned", e)
	}
}
