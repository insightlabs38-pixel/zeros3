package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type historyAnswer5431 struct {
	generation  uint64
	created     time.Time
	commit, cut string
	rows        [][]byte
}

func history5431(ctx context.Context, s *Store, series string, gens []uint64, sql string, c *cache5418, emit func(historyAnswer5431) error) (hits int, err error) {
	for _, gen := range gens {
		if e := ctx.Err(); e != nil {
			return hits, e
		}
		cap, e := s.CaptureAt(series, gen, true)
		if e != nil {
			return hits, e
		}
		if cap.Generation != gen || len(cap.Missing) != 0 {
			return hits, fmt.Errorf("capture incomplete")
		}
		req := &SQLRequest{Version: sqlVersion, SQL: sql, Capture: series, Generation: gen}
		h, rows, hit, e := c.ask(ctx, s, req, true)
		if e != nil {
			return hits, e
		}
		if hit {
			hits++
		}
		for _, f := range h.From {
			j := slices.IndexFunc(cap.Members, func(m CaptureMember) bool { return m.Name == f.Name })
			if j < 0 || cap.Members[j].ID != f.ID || cap.Members[j].Generation != f.Generation || cap.Members[j].Commitment != f.Commitment {
				return hits, fmt.Errorf("capture source mismatch")
			}
		}
		if e = emit(historyAnswer5431{cap.Generation, cap.Created, cap.Commitment, h.Cut, rows}); e != nil {
			return hits, e
		}
	}
	return hits, nil
}
func TestExactCaptureHistoryAnswer5431(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5431"))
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
	c := &cache5418{entries: map[[32]byte]answer5418{}, limit: 64 << 10}
	var answers []historyAnswer5431
	start := time.Now()
	hits, e := history5431(ctx, s, series, gens, q, c, func(a historyAnswer5431) error { answers = append(answers, a); return nil })
	elapsed := time.Since(start)
	if e != nil || len(answers) != 6 {
		t.Fatal("history", hits, len(answers), e)
	}
	for i, a := range answers {
		cap := caps[i]
		if a.generation != cap.Generation || !a.created.Equal(cap.Created) || a.commit != cap.Commitment {
			t.Fatal("history metadata", i)
		}
		from := map[string]SQLFrom{}
		for _, m := range cap.Members {
			from[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
		}
		h, w, e := ordinary5418(ctx, s, &SQLRequest{Version: sqlVersion, SQL: q, From: from})
		if e != nil || h.Cut != a.cut || !equal5418(w, a.rows) {
			t.Fatal("pinned history oracle", i, e)
		}
	}
	for i := 1; i < len(answers); i += 2 {
		if answers[i].cut != answers[i-1].cut || !equal5418(answers[i].rows, answers[i-1].rows) {
			t.Fatal("same-cut duplicate", i)
		}
	}
	if hits != 3 || len(c.entries) != 3 {
		t.Fatal("same-cut reuse", hits, len(c.entries))
	}
	if equal5418(answers[0].rows, answers[2].rows) || equal5418(answers[2].rows, answers[4].rows) {
		t.Fatal("actual generation changes")
	}
	t.Logf("captures%d distinctCuts%d cachedCutReuse%d nativeHistoryNs%d cacheCharged%d", len(answers), len(c.entries), hits, elapsed.Nanoseconds(), c.used)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	i := 0
	hits, e = history5431(ctx, s, series, gens, q, c, func(a historyAnswer5431) error {
		v := answers[i]
		i++
		if a.cut != v.cut || a.commit != v.commit || !equal5418(a.rows, v.rows) {
			return fmt.Errorf("reopen mismatch")
		}
		return nil
	})
	if e != nil || hits != 6 || i != 6 {
		t.Fatal("reopened", hits, i, e)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, e = history5431(cancelled, s, series, gens, q, c, func(historyAnswer5431) error { return nil }); e == nil {
		t.Fatal("cancel")
	}
	if _, e = s.CapturePrune(series, 2); e != nil {
		t.Fatal("isolated capture prune", e)
	}
	if _, e = history5431(ctx, s, series, []uint64{gens[0]}, q, c, func(historyAnswer5431) error { return nil }); e == nil {
		t.Fatal("pruned capture must not serve cached cut")
	}
	if hits, e = history5431(ctx, s, series, gens[len(gens)-2:], q, c, func(historyAnswer5431) error { return nil }); e != nil || hits != 2 {
		t.Fatal("retained history", hits, e)
	}
}
