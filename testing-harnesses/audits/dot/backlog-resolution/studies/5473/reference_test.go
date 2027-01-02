package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func textAdmission5473(ctx context.Context, s *Store, r *RecordsRoot, keys []string) (total, skipped, unknown int64, err error) {
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		return 0, 0, 0, e
	}
	defer rd.Close()
	if rd.root.Commitment() != r.Commitment() {
		return 0, 0, 0, fmt.Errorf("root")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return 0, 0, 0, e
	}
	ids, _, e := qpIDs(src)
	if e != nil {
		return 0, 0, 0, e
	}
	fs := src.fields()
	f := slices.IndexFunc(fs, func(v tqField) bool { return v.Name == "v" && v.Type.Kind == TypedText })
	if f < 0 {
		return 0, 0, 0, fmt.Errorf("field")
	}
	var ordered []string
	for _, k := range keys {
		v := TypedValue{State: TypedPresent, B: []byte(k)}
		ordered = append(ordered, string(TypedAppendOrder(nil, fs[f].Type, &v)))
	}
	slices.Sort(ordered)
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	defer s.beginRead()()
	err = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		var facts *qpGroup
		if g.facts {
			facts = s.qpGroupOf(qpFactKey{g.sum, ids[f]}, len(g.node.kids))
		}
		for j := from; j < to; j++ {
			n := int64(g.node.kids[j].n)
			total += n
			if facts == nil || facts.leaves[j].open {
				unknown += n
				continue
			}
			v := facts.leaves[j]
			if v.n[TypedPresent] == 0 {
				skipped += n
				continue
			}
			if v.lo > v.hi {
				return fmt.Errorf("order")
			}
			i, _ := slices.BinarySearch(ordered, v.lo)
			if i == len(ordered) || ordered[i] > v.hi {
				skipped += n
			}
		}
		return nil
	})
	return
}
func TestNativeTextHeldKey5473(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5473"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct{ Filename, Project, Key, SHA256 string }
	var ev []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		ev = append(ev, x)
	}
	if e = sc.Err(); e != nil || len(ev) != 21559 {
		t.Fatal("fixture", len(ev), e)
	}
	var ps, hs TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"pos","type":"int64"},{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"keytext","type":"text"},{"name":"hash","type":"text"},{"name":"v","type":"text","nullable":true}],"key":["pos"]}`), &ps); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"text","nullable":true}],"key":["id"]}`), &hs); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	order := make([]int, len(ev))
	for i := range order {
		order[i] = i
	}
	sorted := slices.Clone(order)
	slices.SortStableFunc(sorted, func(a, b int) int { return strings.Compare(ev[a].Filename, ev[b].Filename) })
	promoted := 0
	for _, layout := range []string{"natural", "ordered-name", "ordered-common-prefix", "ordered-escaped"} {
		ids := order
		if layout != "natural" {
			ids = sorted
		}
		value := func(at int) string {
			v := ev[at].Filename
			if layout == "ordered-common-prefix" {
				v = strings.Repeat("shared-", 8) + v
			}
			if layout == "ordered-escaped" {
				v = "field\x00" + v
			}
			return v
		}
		p, e := s.TypedCreate(&ps, layout)
		if e != nil {
			t.Fatal(e)
		}
		model := make([]string, len(ev))
		op := func(pos, id, at int, kind string) json.RawMessage {
			v := ev[at]
			var val any = value(at)
			if id%97 == 0 {
				val = nil
			} else {
				model[id] = value(at)
			}
			b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"pos": pos, "id": id, "project": v.Project, "keytext": v.Key, "hash": v.SHA256, "v": val}})
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
		for i := 0; i < len(ids); i += 256 {
			b := &TypedBatch{}
			for j := i; j < min(i+256, len(ids)); j++ {
				b.Raw = append(b.Raw, op(j, ids[j], ids[j], "insert"))
			}
			if _, e = s.TypedCommit(p.ID, b); e != nil {
				t.Fatal(e)
			}
		}
		root, e := s.RecordsRootAt(p.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
		type cohort struct {
			name   string
			root   *RecordsRoot
			keys   []string
			degree map[string]int64
		}
		var cs []cohort
		for _, name := range []string{"cluster", "scattered", "duplicate", "nullmix", "over64", "long-held", "empty"} {
			h, e := s.TypedCreate(&hs, name)
			if e != nil {
				t.Fatal(e)
			}
			degree := map[string]int64{}
			b := &TypedBatch{}
			n := 64
			if name == "over64" {
				n = 96
			}
			if name == "empty" {
				n = 0
			}
			for i := 0; i < n; i++ {
				j := len(ev)/2 + i
				if name == "scattered" || name == "over64" {
					j = i * (len(ev) - 1) / max(1, n-1)
				}
				if name == "duplicate" {
					j = len(ev)/3 + i%4
				}
				if name == "nullmix" {
					j = len(ev)/5 + i
				}
				k := value(sorted[j])
				if name == "long-held" {
					k = strings.Repeat("L", 400) + k
				}
				var x any = k
				if name == "nullmix" && i%5 == 0 {
					x = nil
				} else {
					degree[k]++
				}
				raw, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": x}})
				if e != nil {
					t.Fatal(e)
				}
				b.Raw = append(b.Raw, raw)
			}
			if len(b.Raw) > 0 {
				if _, e = s.TypedCommit(h.ID, b); e != nil {
					t.Fatal(e)
				}
			}
			hr, e := s.RecordsRootAt(h.ID, 0)
			if e != nil {
				t.Fatal(e)
			}
			var keys []string
			for k := range degree {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			cs = append(cs, cohort{name, hr, keys, degree})
		}
		for epoch := 0; epoch < 2; epoch++ {
			if epoch == 1 {
				b := &TypedBatch{}
				for i := 0; i < 32; i++ {
					j := i * 659 % len(ids)
					b.Raw = append(b.Raw, op(j, ids[j], (ids[j]+1234)%len(ev), "put"))
				}
				if _, e = s.TypedCommit(p.ID, b); e != nil {
					t.Fatal(e)
				}
				root, e = s.RecordsRootAt(p.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, c := range cs {
				var count, sum int64
				for i, v := range model {
					if i%97 != 0 {
						n := c.degree[v]
						count += n
						sum += int64(i) * n
					}
				}
				expected := []byte(fmt.Sprintf("[%d,%q]", count, fmt.Sprint(sum)))
				if count == 0 {
					expected = []byte("[0,null]")
				}
				total, skipped, unknown, e := textAdmission5473(ctx, s, root, c.keys)
				if e != nil {
					t.Fatal(e)
				}
				var keyBytes int
				for _, v := range c.keys {
					keyBytes += len(v)
				}
				admit := len(c.keys) > 0 && len(c.keys) <= 64 && keyBytes <= 16<<10 && total > 0 && skipped >= total-total/2
				q := "select count(*),sum(p.id) from p join h on p.v=h.v"
				from := map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, "h": {Records: c.root.ID, Generation: c.root.Gen, Commitment: fmt.Sprintf("%x", c.root.Commitment())}}
				for _, variant := range []string{"forced", "stock", "set"} {
					req := SQLRequest{Version: sqlVersion, SQL: q, From: from}
					if variant == "forced" {
						req.SQL = strings.Replace(q, "p.v=h.v", "p.v||''=h.v", 1)
					}
					if variant == "set" {
						if len(c.keys) == 0 {
							req.SQL += " where false"
						} else {
							var names []string
							for i, k := range c.keys {
								raw, _ := json.Marshal(k)
								req.Params = append(req.Params, raw)
								names = append(names, fmt.Sprintf("$%d", i+1))
							}
							req.SQL += " where p.v in (" + strings.Join(names, ",") + ")"
						}
					}
					var got []byte
					start := time.Now()
					end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
					elapsed := time.Since(start)
					if e != nil || end.Rows != 1 || !bytes.Equal(got, expected) {
						t.Fatal("exact text join", layout, epoch, c.name, variant, string(got), string(expected), e)
					}
					var st sqlStats
					if e = json.Unmarshal(end.Stats, &st); e != nil {
						t.Fatal(e)
					}
					active := bytes.Contains(end.Stats, []byte("held-keys "))
					if active {
						promoted++
						if variant != "stock" || !admit || layout == "ordered-common-prefix" {
							t.Fatal("unexpected text admission", layout, epoch, c.name, variant, admit)
						}
					}
					if variant == "stock" && layout == "ordered-name" && epoch == 0 && (c.name == "cluster" || c.name == "scattered") && !active {
						t.Fatal("expected text dynamic probe", c.name)
					}
					var rows, selected int64
					for _, sc := range st.Scans {
						if sc.Source == "p" && sc.RelStats != nil {
							rows += sc.Rows
							selected += sc.Selected
						}
					}
					t.Logf("layout%s epoch%d cohort%s variant%s dynamic%t unique%d keyBytes%d total%d skipped%d unknown%d admit%t matches%d probeRows%d selected%d elapsedNs%d", layout, epoch, c.name, variant, active, len(c.keys), keyBytes, total, skipped, unknown, admit, count, rows, selected, elapsed.Nanoseconds())
				}
			}
		}
	}

	if promoted == 0 {
		t.Fatal("no text native admission")
	}
	t.Log("promoted", promoted)
}
