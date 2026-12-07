package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type ma406Frame struct {
	name string
	b    []byte
}

func ma406Files(t *testing.T, dir string) []ma406Frame {
	t.Helper()
	entries, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	var out []ma406Frame
	for _, v := range entries {
		s := v.Name()
		if len(s) != 65 {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, s))
		if e != nil {
			t.Fatal(e)
		}
		key, e := decodeHexSHA256(s[1:])
		if e != nil {
			t.Fatal(e)
		}
		if _, ok := rgPlanCacheOpen(b, s[0], key); !ok {
			t.Fatal("bad native frame", s)
		}
		out = append(out, ma406Frame{s, b})
	}
	return out
}

func ma406Pick(t *testing.T, live []ma406Frame, prior []ma406Frame, budget int, costs bool) ([]ma406Frame, int, int) {
	t.Helper()
	active := map[string][]byte{}
	groups := map[byte][]ma406Frame{}
	meta := map[byte]int{}
	for _, f := range live {
		active[f.name] = f.b
	}
	cost := func(w int) int { return (w + 4095) &^ 4095 }
	for _, f := range prior {
		if old, ok := active[f.name]; ok {
			if !bytes.Equal(old, f.b) {
				t.Fatal("frame changed in place; new snapshot must use wire digest")
			}
			continue
		}
		k := f.name[0]
		groups[k] = append(groups[k], f)
		meta[k] += len(f.b) + packRecordBytes
	}
	kinds := []byte{'O', 'P', 'D', 'E', 'S', 'R', 'F', 'C', 'L', 'K', 'N'}
	if costs {
		// Encoder-option/shortlist frames first, with payload sizes as a tie-break prior;
		// the weights are fixed before measurement, not learned from the rollbacks.
		kinds = []byte{'P', 'O', 'D', 'E', 'F', 'C', 'L', 'K', 'N', 'S', 'R'}
	}
	out := slices.Clone(live)
	var sum, n int
	for _, k := range kinds {
		if len(groups[k]) == 0 {
			continue
		}
		need := cost(meta[k] + packFixedBytes)
		if sum+need > budget {
			continue
		}
		out = append(out, groups[k]...)
		sum += need
		n += len(groups[k])
	}
	return out, sum, n
}

func TestMA406ActualRollback(t *testing.T) {
	for _, switchName := range []string{"sketch", "locality"} {
		t.Run(switchName, func(t *testing.T) {
			l := df24Lab(t)
			for j := range 10 {
				key := fmt.Sprintf("family-%03d", j)
				x := b5Text(uint64(399+j), 98<<10)
				l.put(key, x)
				l.put(key, b5Mutate(x, uint64(3990+j), 10))
			}
			l.reclaim()
			var zero OptimizePolicy
			p := zero
			if switchName == "sketch" {
				p.Discovery = "sketch"
			} else {
				p.Locality = []int{0, 64}
			}
			first := df24Graph(t, l.s, zero)
			want := df24Sig(first)
			dir := first.pc.dir
			prior := ma406Files(t, dir)
			first.close()
			alt := df24Graph(t, l.s, p)
			both := ma406Files(t, dir)
			var active []ma406Frame
			for _, f := range both {
				if alt.pc.used[f.name] {
					active = append(active, f)
				}
			}
			alt.close()
			if len(active) == 0 || len(prior) == 0 {
				t.Fatal("insufficient physical revisits")
			}
			phases := []struct {
				budget int
				costs  bool
			}{{0, false}, {32 << 10, false}, {32 << 10, true}, {128 << 10, true}, {512 << 10, true}}
			for _, example := range phases {
				sel, B, n := ma406Pick(t, active, prior, example.budget, example.costs)
				for trial := range 3 {
					e := os.RemoveAll(dir)
					if e != nil {
						t.Fatal(e)
					}
					e = os.MkdirAll(dir, 0700)
					if e != nil {
						t.Fatal(e)
					}
					for _, f := range sel {
						e = os.WriteFile(filepath.Join(dir, f.name), f.b, 0600)
						if e != nil {
							t.Fatal(e)
						}
					}
					start := time.Now()
					returned := df24Graph(t, l.s, zero)
					elapsed := time.Since(start)
					if df24Sig(returned) != want {
						t.Fatal("packed-budget retention changed exact graph", switchName, example)
					}
					st := returned.pc.st
					t.Logf("MA406 switch %s budget %d encode_first %t trial %d selected_prior %d added_pack_model_B %d return_us %d option_hits %d option_misses %d feature_hits %d encodes %d written_B %d",
						switchName, example.budget, example.costs, trial, n, B, elapsed.Microseconds(), st.OptionHits, st.OptionMisses, st.FeatureHits, returned.encs, st.WrittenBytes)
					returned.close()
				}
			}
		})
	}
}
