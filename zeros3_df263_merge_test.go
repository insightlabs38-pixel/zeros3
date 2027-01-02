package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A graph as its text says it: each element by "v" or "e" and its ID, each thing that it has by a name.
type gmText map[string]map[string]string

func gmTextOf(t *testing.T, s *Store, id string, gen uint64) gmText {
	t.Helper()
	g, err := s.GraphOpen(id, gen)
	mustOK(t, err)
	defer g.Close()
	var b bytes.Buffer
	_, err = g.Export(&b)
	mustOK(t, err)
	out := gmText{}
	for _, l := range strings.Split(strings.TrimSpace(b.String()), "\n") {
		var x map[string]json.RawMessage
		mustOK(t, json.Unmarshal([]byte(l), &x))
		for _, kind := range []string{"vertex", "edge"} {
			if x[kind] == nil {
				continue
			}
			var e struct {
				ID         json.Number
				Key, Type  string
				From, To   json.Number
				Labels     []string
				Properties map[string]json.RawMessage
			}
			mustOK(t, json.Unmarshal(x[kind], &e))
			m := map[string]string{}
			if e.Key != "" {
				m["_key"] = e.Key
			}
			for _, l := range e.Labels {
				m[":"+l] = "yes"
			}
			for k, v := range e.Properties {
				m[k] = string(v)
			}
			if kind == "edge" {
				m["_ends"] = e.Type + " " + string(e.From) + " " + string(e.To)
			}
			out[kind[:1]+string(e.ID)] = m
		}
	}
	return out
}

func (e gmText) clone() gmText {
	out := gmText{}
	for k, v := range e {
		out[k] = maps.Clone(v)
	}
	return out
}

// gmMergeModel merges by the rules of the section's comment, without prefer: the merged graph, or conflicts as "kind element what".
func gmMergeModel(b, o, t gmText) (gmText, []string) {
	out := o.clone()
	var bad []string
	same := func(x, y map[string]string) bool { return maps.Equal(x, y) && (x == nil) == (y == nil) }
	all := map[string]bool{}
	for _, m := range []gmText{b, o, t} {
		for k := range m {
			all[k] = true
		}
	}
	for k := range all {
		x, y, z := b[k], o[k], t[k]
		switch {
		case same(x, z) || same(y, z):
		case same(x, y):
			if delete(out, k); z != nil {
				out[k] = maps.Clone(z)
			}
		case x == nil && (y["_key"] == "" || y["_key"] != z["_key"] || y["_ends"] != z["_ends"]):
			bad = append(bad, "id "+k)
		case y == nil || z == nil:
			bad = append(bad, "deleted "+k)
		default:
			fields := map[string]bool{}
			for _, m := range []map[string]string{x, y, z} {
				for f := range m {
					fields[f] = true
				}
			}
			for f := range fields {
				was, ours, theirs := x[f], y[f], z[f]
				if x == nil && f == "_key" {
					was = ours
				}
				switch {
				case ours == theirs || theirs == was:
				case ours == was:
					if out[k][f] = theirs; theirs == "" {
						delete(out[k], f)
					}
				default:
					bad = append(bad, "changed "+k+" "+f)
				}
			}
		}
	}
	for k, e := range out { // who is missing was deleted by one side
		if e["_ends"] == "" {
			continue
		}
		f := strings.Fields(e["_ends"])
		for _, v := range f[1:] {
			if out["v"+v] == nil && !slices.Contains(bad, "deleted v"+v) && !slices.Contains(bad, "end "+k) {
				bad = append(bad, "end "+k)
			}
		}
	}
	keys := map[string]string{}
	for _, k := range slices.Sorted(maps.Keys(out)) {
		if key := out[k]["_key"]; key != "" {
			if keys[k[:1]+key] != "" {
				bad = append(bad, "key "+key)
			}
			keys[k[:1]+key] = k
		}
	}
	slices.Sort(bad)
	return out, slices.Compact(bad)
}

// gmChange makes random changes of a graph.
func gmChange(t *testing.T, s *Store, rnd *rand.Rand, id string, n int, salt string) {
	t.Helper()
	for range n {
		x := gmTextOf(t, s, id, 0)
		var vs, es []string
		for _, k := range slices.Sorted(maps.Keys(x)) {
			if k[0] == 'v' {
				vs = append(vs, k[1:])
			} else {
				es = append(es, k[1:])
			}
		}
		one := func(l []string) string { return l[rnd.IntN(len(l))] }
		var op string
		props := func() string {
			return fmt.Sprintf(`{"%s":%d}`, []string{"a", "b", "c"}[rnd.IntN(3)], rnd.IntN(4))
		}
		switch k := rnd.IntN(12); {
		case k < 2 || len(vs) < 4:
			key := ""
			if rnd.IntN(2) == 0 {
				key = fmt.Sprintf(`"key":"k%d",`, rnd.IntN(30))
			}
			op = `{"op":"insert","vertex":{` + key + `"labels":["A"],"properties":` + props() + `}}`
		case k < 4:
			op = fmt.Sprintf(`{"op":"insert","edge":{"type":"T","from":%s,"to":%s,"properties":%s}}`, one(vs), one(vs), props())
		case k < 7:
			op = fmt.Sprintf(`{"op":"update","vertex":{"id":%s,"properties":%s}}`, one(vs), props())
		case k == 7:
			op = fmt.Sprintf(`{"op":"update","vertex":{"id":%s,"labels":[%s]}}`, one(vs), []string{``, `"A"`, `"B"`, `"A","B"`}[rnd.IntN(4)])
		case k == 8:
			op = fmt.Sprintf(`{"op":"update","vertex":{"id":%s,"rename":"k%d"}}`, one(vs), rnd.IntN(30))
		case k == 9 && len(es) > 0:
			op = fmt.Sprintf(`{"op":"delete","edge":{"id":%s}}`, one(es))
		case k == 10:
			op = fmt.Sprintf(`{"op":"delete","vertex":{"id":%s},"cascade":true}`, one(vs))
		case len(es) > 0:
			op = fmt.Sprintf(`{"op":"update","edge":{"id":%s,"properties":%s}}`, one(es), props())
		default:
			continue
		}
		b := &GraphBatch{}
		mustOK(t, json.Unmarshal([]byte(`{"ops":[`+op+`]}`), b))
		if _, err := s.GraphCommit(id, b); err != nil && !errors.Is(err, errRecordsCheck) { // a key that is there
			t.Fatal(op, err)
		}
	}
}

func gmSchema(t *testing.T) *GraphSchema {
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[{"name":"a","type":"int64","optional":true},{"name":"b","type":"int64","optional":true},{"name":"c","type":"int64","optional":true}],"labels":[{"name":"A"},{"name":"B"}],
		"edge_properties":[{"name":"a","type":"int64","optional":true},{"name":"b","type":"int64","optional":true},{"name":"c","type":"int64","optional":true}],"types":[{"name":"T"}]}`), x))
	return x
}

func TestDF263Merge(t *testing.T) {
	s := newTestStore(t)
	rounds := 40 + 40**df263Long
	merged, kinds := 0, map[string]int{}
	for round := range rounds {
		rnd := rand.New(rand.NewPCG(uint64(round), 8))
		r, err := s.GraphCreate(gmSchema(t), "")
		mustOK(t, err)
		ours := r.ID
		gmChange(t, s, rnd, ours, 16, "")
		apart := round%4 > 0 // or a fork that goes on with the same IDs
		var f *RecordsRoot
		if apart {
			f, err = s.GraphFork(ours, 0, "")
		} else {
			f, err = s.RecordsFork(ours, 0, "")
		}
		mustOK(t, err)
		n := 1 + rnd.IntN(6)
		gmChange(t, s, rnd, ours, n, "o")
		gmChange(t, s, rnd, f.ID, n, "t")
		for again := range 3 {
			b := gmTextOf(t, s, ours, 0)
			base, o, th := b, b, gmTextOf(t, s, f.ID, 0)
			p, err := s.GraphMerge(ours, &GraphMergeRequest{From: RecordsAt{ID: f.ID}, Plan: true})
			mustOK(t, err)
			base = gmTextOf(t, s, p.Base.ID, p.Base.Generation)
			want, bad := gmMergeModel(base, o, th)
			var got []string
			for _, c := range p.Conflicts {
				k := c.Kind + " "
				switch {
				case c.Kind == "key":
					k += c.What
				case c.Vertex != nil:
					k += fmt.Sprint("v", *c.Vertex)
				default:
					k += fmt.Sprint("e", *c.Edge)
				}
				if c.Kind == "changed" {
					k += " " + c.What
				}
				kinds[c.Kind]++
				got = append(got, k)
			}
			slices.Sort(got)
			got = slices.Compact(got)
			if apart && slices.ContainsFunc(got, func(x string) bool { return strings.HasPrefix(x, "id ") }) {
				t.Errorf("round %d: %q, of two ranges", round, got)
			}
			if !apart { // an ID that was passed and is free again: texts do not tell
				for _, x := range got {
					if k, ok := strings.CutPrefix(x, "id "); ok && o[k] == nil && !slices.Contains(bad, x) {
						bad = append(bad, x)
					}
				}
				slices.Sort(bad)
			}
			if !slices.Equal(got, bad) && !(len(got) > 0 && len(bad) > 0 && slices.ContainsFunc(bad, func(x string) bool { return !strings.HasPrefix(x, "changed") })) { // what follows from a conflict may be told or not
				t.Fatalf("round %d.%d: conflicts %q, want %q", round, again, got, bad)
			}
			q := &GraphMergeRequest{From: RecordsAt{ID: f.ID}}
			if len(got) > 0 {
				if x, err := s.GraphMerge(ours, q); err != nil || x.Status != "conflict" || x.Root != nil || !reflect.DeepEqual(gmTextOf(t, s, ours, 0), o) {
					t.Fatalf("round %d: %+v %v", round, x, err)
				}
				if slices.ContainsFunc(got, func(x string) bool { return strings.HasPrefix(x, "key ") }) {
					break
				}
				q.Prefer, q.Renumber = []string{"ours", "theirs"}[rnd.IntN(2)], true
			}
			x, err := s.GraphMerge(ours, q)
			if err != nil {
				t.Fatalf("round %d.%d: prefer %q after %q: %v\nbase %v\nours %v\ntheirs %v", round, again, q.Prefer, got, err, base, o, th)
			}
			if x.Status == "conflict" && slices.ContainsFunc(x.Conflicts, func(c GraphConflict) bool { return c.Kind == "key" }) {
				break
			}
			if c, err := s.GraphCheck(ours, 0); err != nil {
				t.Fatalf("round %d: %+v %v", round, c, err)
			}
			now := gmTextOf(t, s, ours, 0)
			if q.Prefer == "" && !reflect.DeepEqual(now, want) {
				t.Fatalf("round %d: %s\n got %v\nwant %v", round, x.Status, now, want)
			}
			if q.Prefer != "" { // fields and elements that are in no conflict are as they would be, others as one side has them
				for k, e := range now {
					if slices.ContainsFunc(x.Renumbered[map[byte]string{'v': "vertices", 'e': "edges"}[k[0]]], func(y GraphID2) bool { return fmt.Sprint(y.Ours) == k[1:] }) {
						continue
					}
					for f, v := range e {
						if v != o[k][f] && v != th[k][f] && v != base[k][f] && !(f == "_ends" && x.Renumbered != nil) {
							t.Fatalf("round %d: %s %s is %s", round, k, f, v)
						}
					}
				}
			}
			if x.Status == "merged" {
				merged++
			}
			if x.Renumbered != nil {
				break // the two do not speak of the same elements from here on
			}
			if y, err := s.GraphMerge(ours, q); err != nil || y.Status != "unchanged" {
				t.Fatalf("round %d: again: %+v %v", round, y, err)
			}
			if q.Prefer == "" && again == 0 { // the other way round there is nothing to decide, and the same comes out
				z, err := s.GraphMerge(f.ID, &GraphMergeRequest{From: RecordsAt{ID: ours}})
				mustOK(t, err)
				if y := gmTextOf(t, s, f.ID, 0); z.Status == "conflict" || !reflect.DeepEqual(y, now) {
					t.Fatalf("round %d: back: %+v\n got %v\nwant %v", round, z, y, now)
				}
			}
			gmChange(t, s, rnd, ours, 3, "o2")
			gmChange(t, s, rnd, f.ID, 3, "t2")
		}
		mustOK(t, s.RecordsDelete(ours))
		mustOK(t, s.RecordsDelete(f.ID))
	}
	if merged < rounds || len(kinds) < 5 {
		t.Errorf("%d merges, conflicts %v", merged, kinds)
	}
	t.Log(merged, kinds)
}
