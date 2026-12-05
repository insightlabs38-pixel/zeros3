package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type ma95Fan struct {
	seen, leaf, node             map[repPQID][]byte
	r                            *repPQRecipe
	recipeLen, componentB, nodeB int
}

func ma95Policy(t testing.TB, src []byte, policy [3]int, cut repPQCutMode, target int) ma95Fan {
	t.Helper()
	ma95LabFanout = policy
	a := ma95Fan{seen: map[repPQID][]byte{}, leaf: map[repPQID][]byte{}, node: map[repPQID][]byte{}}
	lim := repPQLimits{Hard: true}.norm()
	opts := repPQOptions{Cut: cut, ColumnClasses: true, Limits: lim, Target: target, FixedCount: 61}
	r, _, _, e := repPQEncode(bytes.NewReader(src), int64(len(src)), opts, func(c string, id repPQID, b []byte) error {
		if id != sha256.Sum256(b) {
			t.Fatal("member identity")
		}
		if old, ok := a.seen[id]; ok {
			if !bytes.Equal(old, b) {
				t.Fatal("member mismatch")
			}
		} else {
			a.seen[id] = bytes.Clone(b)
			a.componentB += len(b)
		}
		if c == "node" {
			if _, ok := a.node[id]; !ok {
				a.node[id] = a.seen[id]
				a.nodeB += len(b)
			}
		}
		if strings.HasPrefix(c, "val:") || strings.HasPrefix(c, "lvl:") {
			a.leaf[id] = a.seen[id]
		}
		return nil
	})
	if e != nil {
		t.Fatal(policy, e)
	}
	a.recipeLen = len(r)
	a.r, e = repPQParseRecipe(r, lim)
	if e != nil {
		t.Fatal(policy, e)
	}
	return a
}
func (a ma95Fan) get(id repPQID) ([]byte, error) {
	b, ok := a.seen[id]
	if !ok {
		return nil, io.EOF
	}
	return b, nil
}
func (a ma95Fan) whole(t testing.TB, src []byte) {
	t.Helper()
	var b bytes.Buffer
	if _, e := repPQdecodeRange(&b, a.r, a.get, 0, int64(len(src)), repPQLimits{Hard: true}); e != nil || !bytes.Equal(b.Bytes(), src) {
		t.Fatal("whole", e)
	}
}
func TestMA95Policies(t *testing.T) {
	for _, c := range []string{"NONE", "SNAPPY"} {
		w, e := os.ReadFile(filepath.Join(os.Getenv("MA95_ASSETS"), "base-"+c+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		z, e := os.ReadFile(filepath.Join(os.Getenv("MA95_ASSETS"), "edit-"+c+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		for _, target := range []int{512, 4096} {
			for _, cut := range []repPQCutMode{repPQCutContent, repPQCutFixed} {
				var baseLeaves, editLeaves map[repPQID][]byte
				for _, policy := range [][3]int{{4, 16, 64}, {4, 32, 128}, {8, 64, 256}, {16, 128, 512}, {32, 256, 768}} {
					a := ma95Policy(t, w, policy, cut, target)
					b := ma95Policy(t, z, policy, cut, target)
					a.whole(t, w)
					b.whole(t, z)
					if baseLeaves == nil {
						baseLeaves, editLeaves = a.leaf, b.leaf
					}
					for _, x := range [][2]map[repPQID][]byte{{baseLeaves, a.leaf}, {editLeaves, b.leaf}} {
						if len(x[0]) != len(x[1]) {
							t.Fatal("fanout changed leaf count", c, cut, policy)
						}
						for k, q := range x[0] {
							if !bytes.Equal(q, x[1][k]) {
								t.Fatal("fanout changed leaf bytes", c, cut, policy, k)
							}
						}
					}
					newNodes, newLeaves, newNodeB := 0, 0, 0
					for id, v := range b.node {
						if _, had := a.node[id]; !had {
							newNodes++
							newNodeB += len(v)
						}
					}
					for id := range b.leaf {
						if _, had := a.leaf[id]; !had {
							newLeaves++
						}
					}
					r := rand.New(rand.NewSource(95))
					var size, calls []int
					var out bytes.Buffer
					for range 56 {
						i := r.Intn(len(w) - 4096)
						out.Reset()
						st, e := repPQdecodeRange(&out, a.r, a.get, int64(i), 4096, repPQLimits{Hard: true})
						if e != nil || !bytes.Equal(out.Bytes(), w[i:i+4096]) {
							t.Fatal(c, cut, policy, i, e)
						}
						size = append(size, int(st.Bytes))
						calls = append(calls, st.Components)
					}
					sort.Ints(size)
					sort.Ints(calls)
					t.Logf("fanout %s target=%d cut=%d policy=%v leaves=%d nodes=%d stored=%d node_B=%d recipe_B=%d edit_new_leaves=%d edit_new_nodes=%d edit_new_node_B=%d read_p50_B=%d read_p95_B=%d calls_p50=%d", c, target, cut, policy, len(a.leaf), len(a.node), a.componentB+a.recipeLen, a.nodeB, a.recipeLen, newLeaves, newNodes, newNodeB, size[len(size)/2], size[(len(size)-1)*95/100], calls[len(calls)/2])
				}
			}
		}
	}
	ma95LabFanout = [3]int{repPQnodeMin, repPQnodeAvg, repPQnodeMax}
}
