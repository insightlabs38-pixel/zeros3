package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type query5336 struct {
	Cells, Top []int
	Rows       int
	Dist       []float64
}
type gen5336 struct {
	SHA     string
	Cells   []int
	Queries map[string][]query5336
}
type oracle5336 struct {
	Source      map[string]string
	Mutations   []int
	Generations []gen5336
}
type page5336 struct {
	key  string
	rows []int
	b    []byte
}
type charge5336 struct {
	Policy                                string
	Gen, Pages, Changed, Deleted          int
	ChunkBytes, NodeBytes, RootValueBytes int64
	QueryBytes, QueryPages                map[string]int64
}

func frames5336(policy string, raw [][]byte, cells []int, dim int) (map[string]page5336, map[int]string, error) {
	var seqs [][]int
	all := make([]int, len(raw))
	for i := range all {
		all[i] = i
	}
	switch policy {
	case "input":
		seqs = [][]int{all}
	case "global-cell":
		sort.SliceStable(all, func(i, j int) bool { return cells[all[i]] < cells[all[j]] })
		seqs = [][]int{all}
	case "local-keycut":
		seqs = make([][]int, 256)
		for id, c := range cells {
			if c < 0 || c >= len(seqs) {
				return nil, nil, fmt.Errorf("cell")
			}
			seqs[c] = append(seqs[c], id)
		}
	default:
		return nil, nil, fmt.Errorf("policy")
	}
	pages := map[string]page5336{}
	routes := map[int]string{}
	for c, seq := range seqs {
		from := 0
		for i, id := range seq {
			n := i - from + 1
			cut := n == 64
			if policy == "local-keycut" {
				h := sha256.Sum256(binary.LittleEndian.AppendUint32(nil, uint32(id)))
				cut = n >= 128 || n >= 16 && binary.LittleEndian.Uint64(h[:8])%49 == 0
			}
			if !cut && i != len(seq)-1 {
				continue
			}
			ids := append([]int(nil), seq[from:i+1]...)
			key := fmt.Sprintf("p/%04d/%08d", c, from/64)
			if policy == "local-keycut" {
				key = fmt.Sprintf("p/%04d/%08d", c, ids[0])
			}
			if _, ok := pages[key]; ok {
				return nil, nil, fmt.Errorf("duplicate page")
			}
			wire := binary.LittleEndian.AppendUint32(nil, uint32(len(ids)))
			wire = binary.LittleEndian.AppendUint32(wire, uint32(dim))
			for _, v := range ids {
				if _, ok := routes[v]; ok {
					return nil, nil, fmt.Errorf("duplicate route")
				}
				routes[v] = key
				wire = binary.LittleEndian.AppendUint32(wire, uint32(v))
				for j := 0; j < dim; j++ {
					f := math.Float32frombits(binary.LittleEndian.Uint32(raw[v][j*4:]))
					if f < 0 || f > 255 || float32(byte(f)) != f {
						return nil, nil, fmt.Errorf("raw exact uint8")
					}
					wire = append(wire, byte(f))
				}
			}
			pages[key] = page5336{key, ids, wire}
			from = i + 1
		}
	}
	if len(routes) != len(raw) {
		return nil, nil, fmt.Errorf("route count")
	}
	return pages, routes, nil
}
func decode5336(b []byte, dim int, visit func(int, []byte) error) error {
	if len(b) < 8 || int(binary.LittleEndian.Uint32(b[4:])) != dim {
		return fmt.Errorf("page geometry")
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n < 1 || n > 128 || len(b) != 8+n*(4+dim) {
		return fmt.Errorf("page length")
	}
	for i := 0; i < n; i++ {
		off := 8 + i*(4+dim)
		id := int(binary.LittleEndian.Uint32(b[off:]))
		if e := visit(id, b[off+4:off+4+dim]); e != nil {
			return e
		}
	}
	return nil
}
func actualSHA5336(rows [][]byte) string {
	h := sha256.New()
	for _, r := range rows {
		h.Write(r)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func TestNativeStableCellRecords5336(t *testing.T) {
	source := os.Getenv("ZS_SIFT5315")
	out := os.Getenv("ZS_OUT5336")
	b, e := os.ReadFile(filepath.Join(out, "oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var o oracle5336
	if e = json.Unmarshal(b, &o); e != nil {
		t.Fatal(e)
	}
	raw, dim := readFvec5315(t, filepath.Join(source, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(source, "siftsmall_query.fvecs"))
	learn, ld := readFvec5315(t, filepath.Join(source, "siftsmall_learn.fvecs"))
	if dim != 128 || qd != dim || ld != dim || len(raw) != 10000 || len(qs) != 100 || len(o.Generations) != 4 || len(o.Mutations) != 1024 || actualSHA5336(raw) != o.Source["base"] || actualSHA5336(qs) != o.Source["query"] || actualSHA5336(learn) != o.Source["learn"] {
		t.Fatal("exact source")
	}
	gens := [][][]byte{append([][]byte(nil), raw...)}
	for j, n := range []int{64, 256, 1024} {
		x := append([][]byte(nil), gens[len(gens)-1]...)
		for i, id := range o.Mutations[:n] {
			x[id] = learn[j*1024+i]
		}
		gens = append(gens, x)
	}
	var results []charge5336
	for _, policy := range []string{"input", "global-cell", "local-keycut"} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.RecordsCreate("stable-cell-reference")
		if e != nil {
			t.Fatal(e)
		}
		prev := map[string]page5336{}
		var history []*RecordsRoot
		for gi, values := range gens {
			want := o.Generations[gi]
			if actualSHA5336(values) != want.SHA {
				t.Fatal("generation source")
			}
			pages, routes, e := frames5336(policy, values, want.Cells, dim)
			if e != nil {
				t.Fatal(e)
			}
			var ops []RecordOp
			changes, deletes := 0, 0
			for key, v := range pages {
				old, ok := prev[key]
				if !ok || !bytes.Equal(old.b, v.b) {
					ops = append(ops, RecordOp{Op: "put", Key: key, Value: v.b})
					changes++
				}
			}
			for key := range prev {
				if _, ok := pages[key]; !ok {
					ops = append(ops, RecordOp{Op: "delete", Key: key})
					deletes++
				}
			}
			sort.Slice(ops, func(i, j int) bool { return ops[i].Key < ops[j].Key })
			res, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: ops})
			if e != nil || !res.Committed {
				t.Fatal("native commit", policy, gi, e)
			}
			r = res.Root
			history = append(history, r)
			rd, e := s.RecordsOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			seen := map[int]bool{}
			var total int64
			for key, p := range pages {
				got, ok, e := rd.Get(key)
				if e != nil || !ok || !bytes.Equal(got, p.b) {
					t.Fatal("stored page", key, e)
				}
				total += int64(len(got))
				if e = decode5336(got, dim, func(id int, v []byte) error {
					if id < 0 || id >= len(values) || seen[id] || routes[id] != key {
						return fmt.Errorf("route identity")
					}
					seen[id] = true
					for j, a := range v {
						if math.Float32frombits(binary.LittleEndian.Uint32(values[id][j*4:])) != float32(a) {
							return fmt.Errorf("row bytes")
						}
					}
					return nil
				}); e != nil {
					t.Fatal(e)
				}
			}
			if len(seen) != len(values) || total != r.ValueBytes {
				t.Fatal("native complete coverage", len(seen), total, r.ValueBytes)
			}
			keys0 := make([]string, 0, len(pages))
			for key := range pages {
				keys0 = append(keys0, key)
			}
			sort.Strings(keys0)
			k0 := keys0[0]
			no, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: k0, Value: pages[k0].b}}})
			// Stock recPlan documents that checks alone are non-committing. A repeated put
			// may publish a new generation, but must preserve content and report no new payload.
			if e != nil || !no.Committed || no.Unchanged != 1 || no.Put != 0 || no.Root.Contents() != r.Contents() || no.Root.Parent != r.Commitment() || no.Root.Gen != r.Gen+1 || no.ChunksNew != 0 || no.NodesNew != 0 {
				t.Fatal("same-content put", e, no)
			}
			r = no.Root
			check, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "check", Key: k0, If: "present", SHA256: fmt.Sprintf("%x", sha256.Sum256(pages[k0].b))}}})
			if e != nil || check.Committed || check.Root.Commitment() != r.Commitment() {
				t.Fatal("check-only identity", e)
			}

			c := charge5336{policy, gi, len(pages), changes, deletes, res.ChunkBytes, res.NodeBytes, r.ValueBytes, map[string]int64{}, map[string]int64{}}
			for _, probes := range []string{"2", "4", "16"} {
				for qi, q := range want.Queries[probes] {
					sel := map[int]bool{}
					for _, id := range q.Cells {
						sel[id] = true
					}
					keys := map[string]bool{}
					for id, cell := range want.Cells {
						if sel[cell] {
							keys[routes[id]] = true
						}
					}
					type cand struct {
						id int
						d  float64
					}
					var got []cand
					seen := map[int]bool{}
					for key := range keys {
						page, ok, e := rd.Get(key)
						if e != nil || !ok {
							t.Fatal("query page", e)
						}
						c.QueryBytes[probes] += int64(len(page))
						c.QueryPages[probes]++
						if e = decode5336(page, dim, func(id int, v []byte) error {
							if !sel[want.Cells[id]] {
								return nil
							}
							if seen[id] {
								return fmt.Errorf("duplicate candidate")
							}
							seen[id] = true
							var d float64
							for j, x := range v {
								z := float64(x) - float64(math.Float32frombits(binary.LittleEndian.Uint32(qs[qi][j*4:])))
								d += z * z
							}
							got = append(got, cand{id, d})
							return nil
						}); e != nil {
							t.Fatal(e)
						}
					}
					if len(got) != q.Rows {
						t.Fatal("candidate count", len(got), q.Rows)
					}
					sort.Slice(got, func(i, j int) bool {
						if got[i].d != got[j].d {
							return got[i].d < got[j].d
						}
						return got[i].id < got[j].id
					})
					for i := 0; i < 10; i++ {
						if got[i].id != q.Top[i] || got[i].d != q.Dist[i] {
							t.Fatal("independent oracle", policy, gi, probes, qi, i)
						}
					}
				}
			}
			results = append(results, c)
			t.Logf("%s gen%d changed%d deleted%d chunks%d nodes%d root payload%d 4probe selected bytes%d", policy, gi, changes, deletes, c.ChunkBytes, c.NodeBytes, c.RootValueBytes, c.QueryBytes["4"])
			rd.Close()
			prev = pages
		}
		// All historic native roots remain available and unchanged.
		for _, old := range history {
			r, e := s.RecordsRootAt(old.ID, old.Gen)
			if e != nil || r.Commitment() != old.Commitment() {
				t.Fatal("history", e)
			}
		}
		s.Close()
	}
	b, e = json.MarshalIndent(results, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "native-layout.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
