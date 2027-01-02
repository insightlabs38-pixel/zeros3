package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type ends5489 struct{ A, B uint64 }
type window5489 struct {
	Quarter   string
	Snapshots []struct{ Name, SHA256 string }
}

func read5489(t *testing.T, p string) map[ends5489]string {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	m := map[ends5489]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		a := strings.Fields(sc.Text())
		if len(a) == 0 || strings.HasPrefix(a[0], "#") {
			continue
		}
		if len(a) != 3 {
			t.Fatal(a)
		}
		v, e := strconv.ParseUint(a[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		w, e := strconv.ParseUint(a[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		k := ends5489{v, w}
		if _, ok := m[k]; ok {
			t.Fatal("duplicate ends")
		}
		m[k] = a[2]
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	return m
}

type edge5489 struct {
	A, B uint64
	L    string
}
type span5489 struct{ Lo, Hi int }
type lifetime5489 struct {
	Edge  edge5489
	Spans []span5489
}
type receipt5489 struct {
	ID                 string
	Gen                uint64
	Commitment, Schema string
	Ordinal            int
}
type catalogue5489 struct {
	Receipts  []receipt5489
	Lifetimes []lifetime5489
}

func fromRow5489(r *TypedRow) (edge5489, error) {
	if r == nil || len(r.Values) != 3 {
		return edge5489{}, fmt.Errorf("row shape")
	}
	v := r.Values
	for _, x := range v {
		if x.State != TypedPresent {
			return edge5489{}, fmt.Errorf("nonpresent graph edge")
		}
	}
	return edge5489{uint64(v[0].Int()), uint64(v[1].Int()), string(v[2].B)}, nil
}
func rootReceipt5489(r *RecordsRoot, i int) receipt5489 {
	return receipt5489{r.ID, r.Gen, fmt.Sprintf("%x", r.Commitment()), fmt.Sprintf("%x", r.SchemaHash), i}
}
func nativeEdges5489(s *Store, p receipt5489) (map[edge5489]bool, error) {
	r, e := s.RecordsRootAt(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	if rootReceipt5489(r, p.Ordinal) != p {
		return nil, fmt.Errorf("foreign generation receipt")
	}
	tr, e := s.TypedOpen(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	defer tr.Close()
	out := map[edge5489]bool{}
	q := TypedScan{Fields: []string{"from", "to", "label"}, Limit: 4096}
	for {
		st, e := tr.Scan(q, func(r *TypedRow) error {
			x, e := fromRow5489(r)
			if e != nil {
				return e
			}
			if out[x] {
				return fmt.Errorf("duplicate edge")
			}
			out[x] = true
			return nil
		})
		if e != nil {
			return nil, e
		}
		if st.Next == "" {
			break
		}
		if st.Next == q.After {
			return nil, fmt.Errorf("stalled scan")
		}
		q.After = st.Next
	}
	return out, nil
}
func equalEdges5489(a, b map[edge5489]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
func (c *catalogue5489) at(s *Store, i int, p receipt5489) (map[edge5489]bool, error) {
	if i < 0 || i >= len(c.Receipts) || c.Receipts[i] != p || p.Ordinal != i {
		return nil, fmt.Errorf("invalid historical receipt")
	}
	r, e := s.RecordsRootAt(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	if rootReceipt5489(r, i) != p {
		return nil, fmt.Errorf("root commitment changed")
	}
	out := map[edge5489]bool{}
	for _, e := range c.Lifetimes {
		for _, v := range e.Spans {
			if v.Lo <= i && i < v.Hi {
				out[e.Edge] = true
				break
			}
		}
	}
	return out, nil
}
func TestNativeTemporalIntervals5489(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZS_CAIDA_WINDOWS5485"))
	if e != nil {
		t.Fatal(e)
	}
	var windows []window5489
	if e = json.Unmarshal(raw, &windows); e != nil || len(windows) != 2 {
		t.Fatal(e)
	}
	for _, w := range windows {
		db := t.TempDir()
		s, e := OpenStore(db)
		if e != nil {
			t.Fatal(e)
		}
		schema := &TypedSchema{}
		if e = schema.UnmarshalJSON([]byte(`{"fields":[{"id":1,"name":"from","type":"uint64"},{"id":2,"name":"to","type":"uint64"},{"id":4,"name":"label","type":"text"}],"key":["from","to"]}`)); e != nil {
			t.Fatal(e)
		}
		src, e := s.TypedCreate(schema, "history")
		if e != nil {
			t.Fatal(e)
		}
		prev := map[ends5489]string{}
		active := map[edge5489]int{}
		closed := map[edge5489][]span5489{}
		var roots []receipt5489
		var truths []map[edge5489]bool
		var changed, full int
		for i, shot := range w.Snapshots {
			now := read5489(t, filepath.Join(os.Getenv("ZS_CAIDA_DIR5485"), shot.Name))
			truth := map[edge5489]bool{}
			batch := &TypedBatch{}
			var keys []ends5489
			for k, l := range now {
				truth[edge5489{k.A, k.B, l}] = true
				if old, ok := prev[k]; !ok || old != l {
					keys = append(keys, k)
				}
			}
			for k := range prev {
				if _, ok := now[k]; !ok {
					keys = append(keys, k)
				}
			}
			slices.SortFunc(keys, func(a, b ends5489) int {
				if a.A < b.A {
					return -1
				}
				if a.A > b.A {
					return 1
				}
				if a.B < b.B {
					return -1
				}
				if a.B > b.B {
					return 1
				}
				return 0
			})
			for _, k := range keys {
				l, ok := now[k]
				op := TypedOp{Op: "delete", Key: []TypedValue{TypedUint(k.A), TypedUint(k.B)}}
				if ok {
					op.Op = "put"
					op.Set = []TypedCell{{4, TypedBytes(l)}}
				}
				batch.Ops = append(batch.Ops, op)
			}
			res, e := s.TypedCommit(src.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			p := rootReceipt5489(res.Root, i)
			roots = append(roots, p)
			truths = append(truths, truth)
			full += len(truth)
			if i == 0 {
				all, e := nativeEdges5489(s, p)
				if e != nil || !equalEdges5489(all, truth) {
					t.Fatal("initial", e)
				}
				for k := range all {
					active[k] = 0
				}
			} else {
				n := 0
				a, b, e := s.TypedDiff(src.ID, roots[i-1].Gen, src.ID, p.Gen, []string{"from", "to", "label"}, false, func(ch *TypedRowChange) error {
					n++
					if ch.From != nil {
						v, e := fromRow5489(ch.From)
						if e != nil {
							return e
						}
						start, ok := active[v]
						if !ok {
							return fmt.Errorf("inactive removal")
						}
						closed[v] = append(closed[v], span5489{start, i})
						delete(active, v)
					}
					if ch.To != nil {
						v, e := fromRow5489(ch.To)
						if e != nil {
							return e
						}
						if _, ok := active[v]; ok {
							return fmt.Errorf("duplicate addition")
						}
						active[v] = i
					}
					return nil
				})
				if e != nil || rootReceipt5489(a, i-1) != roots[i-1] || rootReceipt5489(b, i) != p || n != len(batch.Ops) {
					t.Fatal("native diff identity", n, len(batch.Ops), e)
				}
				changed += n
			}
			if len(active) != len(truth) {
				t.Fatal("active cardinality")
			}
			for x := range active {
				if !truth[x] {
					t.Fatal("active source exact")
				}
			}
			prev = now
			t.Logf("window%s epoch%d rows%d diffRows%d gen%d", w.Quarter, i, len(truth), len(batch.Ops), p.Gen)
		}
		for k, v := range active {
			closed[k] = append(closed[k], span5489{v, len(roots)})
		}
		c := catalogue5489{Receipts: roots}
		for k, v := range closed {
			for i, p := range v {
				if p.Lo < 0 || p.Hi > len(roots) || p.Lo >= p.Hi || i > 0 && v[i-1].Hi >= p.Lo {
					t.Fatal("interval")
				}
			}
			c.Lifetimes = append(c.Lifetimes, lifetime5489{k, v})
		}
		slices.SortFunc(c.Lifetimes, func(a, b lifetime5489) int {
			if a.Edge.A < b.Edge.A {
				return -1
			}
			if a.Edge.A > b.Edge.A {
				return 1
			}
			if a.Edge.B < b.Edge.B {
				return -1
			}
			if a.Edge.B > b.Edge.B {
				return 1
			}
			return strings.Compare(a.Edge.L, b.Edge.L)
		})
		encoded, e := json.Marshal(&c)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(encoded)
		var decoded catalogue5489
		if e = json.Unmarshal(encoded, &decoded); e != nil {
			t.Fatal(e)
		}
		round, e := json.Marshal(&decoded)
		if e != nil || !bytes.Equal(round, encoded) {
			t.Fatal("carrier replay", e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(db)
		if e != nil {
			t.Fatal(e)
		}
		for i, p := range roots {
			actual, e := decoded.at(s, i, p)
			if e != nil {
				t.Fatal(e)
			}
			fullNative, e := nativeEdges5489(s, p)
			if e != nil || !equalEdges5489(actual, fullNative) || !equalEdges5489(actual, truths[i]) {
				t.Fatal("historical exact root", i, e)
			}
		}
		bad := roots[0]
		bad.Commitment = roots[1].Commitment
		if _, e = decoded.at(s, 0, bad); e == nil {
			t.Fatal("mismatched root")
		}
		bad = roots[0]
		bad.ID = newUUIDv7()
		if _, e = decoded.at(s, 0, bad); e == nil {
			t.Fatal("foreign root")
		}
		if _, e = s.RecordsRetain(src.ID, 1); e != nil {
			t.Fatal(e)
		}
		if _, e = decoded.at(s, 0, roots[0]); e == nil {
			t.Fatal("pruned authority must refuse")
		}
		if a, e := decoded.at(s, len(roots)-1, roots[len(roots)-1]); e != nil || !equalEdges5489(a, truths[len(roots)-1]) {
			t.Fatal("retained head", e)
		}
		t.Logf("window%s captures%d uniqueEdges%d changedRows%d fullRows%d receiptCarrierBytes%d digest%x", w.Quarter, len(roots), len(closed), changed, full, len(encoded), h)
		s.Close()
	}
}
