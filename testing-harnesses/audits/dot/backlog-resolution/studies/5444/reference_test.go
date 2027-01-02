package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type pair5444 struct {
	id int64
	n  int
}

func TestActualNativeJoinPredicate5444(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5444"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		V                              int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("source", len(rows), e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema, hs TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"pos","type":"int64"},{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"v","type":"int64","nullable":true}],"key":["pos"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &hs); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	candidate := os.Getenv("ZS_CANDIDATE5444") != ""
	var promoted int
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	sorted := slices.Clone(order)
	slices.SortFunc(sorted, func(a, b int) int {
		if rows[a].V < rows[b].V {
			return -1
		}
		if rows[a].V > rows[b].V {
			return 1
		}
		return a - b
	})
	op := func(pos, id, at int, kind string) json.RawMessage {
		x := rows[at]
		var val any = x.V
		if id%97 == 0 {
			val = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"pos": pos, "id": id, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "v": val}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	type cohort struct {
		name string
		root *RecordsRoot
		held map[int64]int
	}
	var cs []cohort
	for _, name := range []string{"cluster", "scattered", "duplicate", "nullmix", "over64", "oversized", "empty"} {
		r, e := s.TypedCreate(&hs, name)
		if e != nil {
			t.Fatal(e)
		}
		h := map[int64]int{}
		q := &TypedBatch{}
		if name != "empty" {
			n := 64
			if name == "over64" {
				n = 96
			}
			if name == "oversized" {
				n = 160
			}
			for i := 0; i < n; i++ {
				var at int
				switch name {
				case "cluster":
					at = sorted[len(rows)/2+i]
				case "scattered":
					at = sorted[i*(len(rows)-1)/63]
				case "duplicate":
					at = sorted[len(rows)/3+i%4]
				case "nullmix":
					at = sorted[len(rows)/2+i]
				case "over64", "oversized":
					at = sorted[i*(len(rows)-1)/(n-1)]
				}
				v := rows[at].V
				var held any = v
				if name == "nullmix" && i%5 == 0 {
					held = nil
				} else {
					h[v]++
				}
				b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": held}})
				if e != nil {
					t.Fatal(e)
				}
				q.Raw = append(q.Raw, b)
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		hr, e := s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		cs = append(cs, cohort{name, hr, h})
	}
	for _, layout := range []string{"natural", "ordered-value"} {
		ids := order
		if layout == "ordered-value" {
			ids = sorted
		}
		p, e := s.TypedCreate(&schema, layout)
		if e != nil {
			t.Fatal(e)
		}
		for at := 0; at < len(ids); at += 256 {
			q := &TypedBatch{}
			for j := at; j < min(at+256, len(ids)); j++ {
				q.Raw = append(q.Raw, op(j, ids[j], ids[j], "insert"))
			}
			if _, e = s.TypedCommit(p.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		root, e := s.RecordsRootAt(p.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
			t.Fatal("native facts analyze", e)
		}
		for epoch := 0; epoch < 2; epoch++ {
			if epoch == 1 {
				q := &TypedBatch{}
				for i := 0; i < 32; i++ {
					j := i * 659 % len(ids)
					q.Raw = append(q.Raw, op(j, ids[j], (ids[j]+1234)%len(rows), "put"))
				}
				if _, e = s.TypedCommit(p.ID, q); e != nil {
					t.Fatal(e)
				}
				root, e = s.RecordsRootAt(p.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
			}

			for _, c := range cs {
				const baseSQL = "select p.id,count(*) n from p join h on p.v=h.v"
				keys := make([]int64, 0, len(c.held))
				for k := range c.held {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				variants := []struct{ name, pred string }{{"stock", ""}}
				if len(keys) == 0 {
					variants = append(variants, struct{ name, pred string }{"range", " where false"}, struct{ name, pred string }{"set", " where false"})
				} else {
					parts := make([]string, len(keys))
					for i, k := range keys {
						parts[i] = fmt.Sprint(k)
					}
					variants = append(variants, struct{ name, pred string }{"range", fmt.Sprintf(" where p.v >= %d and p.v <= %d", keys[0], keys[len(keys)-1])}, struct{ name, pred string }{"set", " where p.v in (" + strings.Join(parts, ",") + ")"})
				}
				var baseline []pair5444
				for _, v := range variants {
					var want []pair5444
					st := time.Now()
					end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: baseSQL + v.pred + " group by p.id order by p.id", From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, "h": {Records: c.root.ID, Generation: c.root.Gen, Commitment: fmt.Sprintf("%x", c.root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error {
						var a []int64
						if e := json.Unmarshal(b, &a); e != nil {
							return e
						}
						if len(a) != 2 {
							return fmt.Errorf("join row arity")
						}
						want = append(want, pair5444{a[0], int(a[1])})
						return nil
					})
					elapsed := time.Since(st)
					if e != nil {
						t.Fatal("native SQL variant", layout, epoch, c.name, v.name, e)
					}
					if v.name == "stock" {
						baseline = want
					} else if !slices.Equal(want, baseline) {
						t.Fatal("variant exact", layout, epoch, c.name, v.name, len(want), len(baseline))
					}
					var stats struct {
						Plan    *BagStats
						Scans   []*sqlScanned
						Spilled int64 `json:"spilled_bytes"`
					}
					if e = json.Unmarshal(end.Stats, &stats); e != nil {
						t.Fatal(e)
					}
					var rows, selected, parts, left, read int64
					for _, sc := range stats.Scans {
						if sc.RelStats != nil && sc.Source == "p" {
							rows += sc.Rows
							selected += sc.Selected
							parts += sc.Parts
							left += sc.Left
							read += sc.BytesRead
						}
					}
					var pushed func(*BagStats) bool
					pushed = func(b *BagStats) bool {
						if b == nil {
							return false
						}
						if strings.HasPrefix(b.How, "held-keys ") {
							return true
						}
						for _, x := range b.Inputs {
							if pushed(x) {
								return true
							}
						}
						return false
					}
					active := pushed(stats.Plan)
					if active {
						promoted++
						if !candidate || v.name != "stock" || len(keys) > 64 || c.name == "oversized" || c.name == "empty" {
							t.Fatal("unexpected dynamic probe", layout, epoch, c.name, v.name)
						}
					}
					if active && layout == "natural" && c.name == "scattered" {
						t.Fatal("unselective natural scattered probe admitted")
					}
					if candidate && v.name == "stock" && layout == "ordered-value" && epoch == 0 && (c.name == "cluster" || c.name == "scattered") && !active {
						t.Fatal("expected dynamic probe", c.name)
					}
					hash := sha256.New()
					for _, p := range want {
						fmt.Fprintf(hash, "%d:%d;", p.id, p.n)
					}
					t.Logf("case layout%s epoch%d cohort%s variant%s matches%d digest%x", layout, epoch, c.name, v.name, len(want), hash.Sum(nil))
					t.Logf("layout%s epoch%d cohort%s variant%s dynamic%t matches%d probeRows%d selected%d parts%d left%d bytes%d spill%d totalScans%d elapsedNs%d", layout, epoch, c.name, v.name, active, len(want), rows, selected, parts, left, read, stats.Spilled, len(stats.Scans), elapsed.Nanoseconds())
				}
			}
			for _, query := range []string{"select count(*) from p left join h on p.v=h.v", "select count(*) from p join h on p.v+0=h.v", "select count(*) from p join h on p.v=h.v and p.id>0"} {
				var actual []byte
				end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: query, From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, "h": {Records: cs[0].root.ID, Generation: cs[0].root.Gen, Commitment: fmt.Sprintf("%x", cs[0].root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { actual = append(actual, b...); return nil })
				if e != nil || end.Rows != 1 {
					t.Fatal("control", query, e)
				}
				if strings.Contains(string(end.Stats), "held-keys ") {
					t.Fatal("unsupported shape used filter", query)
				}
				t.Logf("case control layout%s epoch%d query%q digest%x", layout, epoch, query, sha256.Sum256(actual))
			}

		}
	}
	if candidate && promoted == 0 {
		t.Fatal("no dynamic probes")
	}
	t.Log("promoted", promoted)
}
