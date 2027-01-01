package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestTypedJoinModes5115(t *testing.T) {
	root := os.Getenv("ZS_ROOT5115")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		ID      string `json:"id"`
		Project string `json:"project"`
		V       uint64 `json:"v"`
	}
	var data [2][]row
	for i, p := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(root, p))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 64<<10), 2<<20)
		for sc.Scan() {
			b := sc.Bytes()
			if i == 0 {
				var x struct {
					Value string `json:"value"`
				}
				must(json.Unmarshal(b, &x))
				b = []byte(x.Value)
			}
			var r row
			must(json.Unmarshal(b, &r))
			data[i] = append(data[i], r)
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
	}
	type oracle struct {
		Field, Mode, SHA string
		Full             bool
		Rows             int64
		Missing          int64 `json:"missing_side"`
	}
	want := map[string]oracle{}
	f, e := os.Open(filepath.Join(root, "studies/5115/out/oracle.jsonl"))
	must(e)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x oracle
		must(json.Unmarshal(sc.Bytes(), &x))
		want[x.Field+"/"+x.Mode] = x
	}
	must(sc.Err())
	must(f.Close())
	if len(data[0]) != 16000 || len(data[1]) != 21559 {
		t.Fatal("source counts")
	}
	for _, profile := range []string{"id", "size", "project"} {
		t.Run(profile, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			typ := TypedType{Kind: TypedText}
			if profile == "size" {
				typ.Kind = TypedUint64
			}
			schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "join", Type: typ, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}}}
			var reader [2]*TypedReader
			for i, rows := range data {
				head, e := s.TypedCreate(schema, "native join reference")
				must(e)
				for off := 0; off < len(rows); off += 2048 {
					batch := TypedBatch{Expect: head.Gen}
					for _, r := range rows[off:min(off+2048, len(rows))] {
						v := TypedBytes(r.ID)
						if profile == "size" {
							v = TypedUint(r.V)
						}
						if profile == "project" {
							v = TypedBytes(r.Project)
						}
						batch.Ops = append(batch.Ops, TypedOp{Op: "put", Key: []TypedValue{v, TypedBytes(r.ID)}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(r.Project)}}})
					}
					res, e := s.TypedCommit(head.ID, &batch)
					must(e)
					head = res.Root
				}
				reader[i], e = s.TypedOpen(head.ID, head.Gen)
				must(e)
				defer reader[i].Close()
			}
			display := func(v TypedValue) string {
				if profile == "size" {
					return strconv.FormatUint(v.Uint(), 10)
				}
				return string(v.B)
			}
			emit := func(h interface{ Write([]byte) (int, error) }, missing *int64) func(*TypedRow, *TypedRow) error {
				return func(a, b *TypedRow) error {
					right := "-"
					if b == nil {
						*missing++
					} else {
						if display(a.Values[0]) != display(b.Values[0]) {
							t.Fatal("joined prefix differs")
						}
						right = string(b.Values[1].B)
					}
					_, e := fmt.Fprintf(h, "%s\t%s\t%s\n", display(a.Values[0]), a.Values[1].B, right)
					return e
				}
			}
			for _, mode := range []string{"left", "semi", "anti"} {
				oracle := want[profile+"/"+mode]
				q := TypedJoinScan{Mode: mode, PrefixFields: 1, LeftFields: []string{"join", "id"}}
				if mode == "left" {
					q.RightFields = []string{"join", "id"}
				}
				for cycle := 0; cycle < 2; cycle++ {
					q.After = ""
					q.MaxGroupBytes = 0
					q.Limit = 0
					if cycle == 1 {
						q.MaxGroupBytes = 1
					}
					if !oracle.Full {
						q.Limit = oracle.Rows
					}
					h := sha256.New()
					var missing int64
					st, e := reader[1].ScanJoin(context.Background(), reader[0], q, emit(h, &missing))
					must(e)
					if st.Pairs != oracle.Rows || missing != oracle.Missing || hex.EncodeToString(h.Sum(nil)) != oracle.SHA || oracle.Full && st.Next != "" {
						t.Fatal("mode exact", profile, mode, cycle, st, missing, oracle)
					}
					if mode != "left" && (st.ReplayedGroups != 0 || st.PeakGroupBytes != 0) {
						t.Fatal("existence join decoded right groups", mode, st)
					}
				}
				// Page across matched/unmatched boundaries and high-skew groups.
				h := sha256.New()
				var n, missing int64
				var token string
				q.After = ""
				q.MaxGroupBytes = 1024
				for {
					q.Limit = 257
					if !oracle.Full {
						q.Limit = min(q.Limit, oracle.Rows-n)
					}
					if q.Limit == 0 {
						break
					}
					st, e := reader[1].ScanJoin(context.Background(), reader[0], q, emit(h, &missing))
					must(e)
					n += st.Pairs
					if st.Next == "" {
						break
					}
					if st.Pairs != q.Limit {
						t.Fatal("partial token", profile, mode, st)
					}
					if token == "" {
						token = st.Next
					}
					q.After = st.Next
					if !oracle.Full && n == oracle.Rows {
						break
					}
				}
				if n != oracle.Rows || missing != oracle.Missing || hex.EncodeToString(h.Sum(nil)) != oracle.SHA {
					t.Fatal("paged mode exact", profile, mode, n, missing, oracle)
				}
				if token != "" {
					q.After = token
					q.Mode = "inner"
					if _, e := reader[1].ScanJoin(context.Background(), reader[0], q, func(*TypedRow, *TypedRow) error { return nil }); e == nil {
						t.Fatal("mode token accepted")
					}
				}
				t.Logf("profile=%s mode=%s rows=%d nil_right=%d full=%v exact=true", profile, mode, n, missing, oracle.Full)
			}
			// Inner cursor digest exactly matches the previous accepted wire.
			q := TypedJoinScan{PrefixFields: 1, LeftFields: []string{"join", "id"}, RightFields: []string{"join", "id"}, Limit: 1}
			st, e := reader[1].ScanJoin(context.Background(), reader[0], q, func(a, b *TypedRow) error {
				if b == nil {
					t.Fatal("inner nil")
				}
				return nil
			})
			must(e)
			if st.Next == "" {
				t.Fatal("expected old token")
			}
			raw, e := base64.RawURLEncoding.DecodeString(st.Next)
			must(e)
			var p typedJoinPosition
			must(json.Unmarshal(raw, &p))
			wire, e := json.Marshal(struct {
				Prefix      int
				Left, Right []string
				Sizes       bool
			}{q.PrefixFields, q.LeftFields, q.RightFields, q.Sizes})
			must(e)
			sum := sha256.Sum256(wire)
			if p.Query != hex.EncodeToString(sum[:]) {
				t.Fatal("inner previous digest")
			}
			q.Mode = "inner"
			q.After = st.Next
			if _, e = reader[1].ScanJoin(context.Background(), reader[0], q, func(*TypedRow, *TypedRow) error { return nil }); e != nil {
				t.Fatal("explicit inner old token", e)
			}
		})
	}
}

func TestTypedJoinEmptyModes5115(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 2, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}}}
	l, e := s.TypedCreate(schema, "left")
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(schema, "empty right")
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.TypedCommit(l.ID, &TypedBatch{Expect: l.Gen, Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedUint(1)}}, {Op: "put", Key: []TypedValue{TypedUint(2)}}}})
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.TypedOpen(l.ID, x.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	for _, mode := range []string{"left", "anti", "semi", "inner"} {
		q := TypedJoinScan{Mode: mode, PrefixFields: 1, Limit: 1}
		var got []uint64
		for {
			st, e := a.ScanJoin(context.Background(), b, q, func(l, r *TypedRow) error {
				if r != nil {
					t.Fatal("empty right")
				}
				got = append(got, l.Values[0].Uint())
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if st.Next == "" {
				break
			}
			q.After = st.Next
		}
		if mode == "left" || mode == "anti" {
			if len(got) != 2 || got[0] != 1 || got[1] != 2 {
				t.Fatal(mode, got)
			}
		} else if len(got) != 0 {
			t.Fatal(mode, got)
		}
	}
	for _, q := range []TypedJoinScan{{Mode: "unknown", PrefixFields: 1}, {Mode: "semi", PrefixFields: 1, RightFields: []string{"id"}}} {
		if _, e := a.ScanJoin(context.Background(), b, q, func(*TypedRow, *TypedRow) error { return nil }); e == nil {
			t.Fatal("invalid join accepted")
		}
	}
}
