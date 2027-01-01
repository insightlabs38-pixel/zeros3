package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestTypedJoinNative5095(t *testing.T) {
	root := os.Getenv("ZS_ROOT5095")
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
		Field      string
		Rows       int64
		Left       int64  `json:"left_only"`
		Right      int64  `json:"right_only"`
		SHA        string `json:"sha256"`
		PrefixSHA  string `json:"prefix_sha"`
		PrefixRows int64  `json:"prefix_rows"`
	}
	want := map[string]oracle{}
	f, e := os.Open(filepath.Join(root, "studies/5095/out/oracle.jsonl"))
	must(e)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x oracle
		must(json.Unmarshal(sc.Bytes(), &x))
		want[x.Field] = x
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
			emit := func(h interface{ Write([]byte) (int, error) }) func(*TypedRow, *TypedRow) error {
				return func(a, b *TypedRow) error {
					if display(a.Values[0]) != display(b.Values[0]) {
						t.Fatal("unequal joined keys")
					}
					_, e := fmt.Fprintf(h, "%s\t%s\t%s\n", display(a.Values[0]), a.Values[1].B, b.Values[1].B)
					return e
				}
			}
			q := TypedJoinScan{PrefixFields: 1, LeftFields: []string{"join", "id"}, RightFields: []string{"join", "id"}}
			w := want[profile]
			if profile != "project" {
				for cycle := 0; cycle < 2; cycle++ {
					q.MaxGroupBytes = 0
					if cycle == 1 {
						q.MaxGroupBytes = 1
					}
					h := sha256.New()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					begin := time.Now()
					st, e := reader[0].ScanJoin(context.Background(), reader[1], q, emit(h))
					must(e)
					runtime.ReadMemStats(&b)
					if st.Pairs != w.Rows || st.Next != "" || hex.EncodeToString(h.Sum(nil)) != w.SHA {
						t.Fatal("full native join", profile, st, hex.EncodeToString(h.Sum(nil)), w)
					}
					if cycle == 1 && st.ReplayedGroups == 0 {
						t.Fatal("budget did not trigger replay")
					}
					t.Logf("profile=%s full pairs=%d budget=%d peak_group_descriptor_estimate=%d replayed=%d alloc=%d elapsed=%s oracle=true", profile, st.Pairs, q.MaxGroupBytes, st.PeakGroupBytes, st.ReplayedGroups, b.TotalAlloc-a.TotalAlloc, time.Since(begin))
				}
			}
			// Page across original group boundaries and the middle of a skewed group,
			// forcing private descriptor replay under a tiny caching target.
			q.MaxGroupBytes = 1024
			q.Limit = 257
			h := sha256.New()
			var n, replayed int64
			var firstToken string
			for n < w.PrefixRows {
				q.Limit = min(int64(257), w.PrefixRows-n)
				st, e := reader[0].ScanJoin(context.Background(), reader[1], q, emit(h))
				must(e)
				if st.Pairs != q.Limit || st.Next == "" {
					t.Fatal("native join page", profile, st, q.Limit)
				}
				if firstToken == "" {
					firstToken = st.Next
				}
				n += st.Pairs
				replayed += st.ReplayedGroups
				q.After = st.Next
			}
			if n != w.PrefixRows || hex.EncodeToString(h.Sum(nil)) != w.PrefixSHA {
				t.Fatal("prefix oracle", profile, n, hex.EncodeToString(h.Sum(nil)), w)
			}
			if profile == "project" && replayed == 0 {
				t.Fatal("skew did not trigger bounded replay")
			}
			t.Logf("profile=%s paginated prefix=%d exact SQLite digest, budget1024 replayed=%d", profile, n, replayed)
			// Continuation binds projection and both input commitments.
			q.After = firstToken
			q.RightFields = []string{"id"}
			if _, e := reader[0].ScanJoin(context.Background(), reader[1], q, func(*TypedRow, *TypedRow) error { return nil }); e == nil {
				t.Fatal("projection change accepted")
			}
			q.RightFields = []string{"join", "id"}
			if _, e := reader[1].ScanJoin(context.Background(), reader[0], q, func(*TypedRow, *TypedRow) error { return nil }); e == nil {
				t.Fatal("reversed roots accepted")
			}
			q.After = ""
			q.PrefixFields = 0
			if _, e := reader[0].ScanJoin(context.Background(), reader[1], q, func(*TypedRow, *TypedRow) error { return nil }); e == nil {
				t.Fatal("zero prefix")
			}
			q.PrefixFields = 1
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, e := reader[0].ScanJoin(ctx, reader[1], q, func(*TypedRow, *TypedRow) error { return nil }); !errors.Is(e, context.Canceled) {
				t.Fatal("context", e)
			}
			stop := errors.New("stop callback")
			if _, e := reader[0].ScanJoin(context.Background(), reader[1], q, func(*TypedRow, *TypedRow) error { return stop }); !errors.Is(e, stop) {
				t.Fatal("callback", e)
			}

			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v)
			}
		})
	}
}
