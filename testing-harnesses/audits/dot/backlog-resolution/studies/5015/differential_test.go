package sidecar

import (
	"crypto/sha256"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func randomKey5015(r *rand.Rand, mode int) string {
	var b []byte
	switch mode {
	case 0:
		for i := 0; i < 1+r.Intn(24); i++ {
			b = append(b, byte(1+r.Intn(255)))
		}
	case 1:
		b = append(b, strings.Repeat("a", 1+r.Intn(20))...)
		b = append(b, byte(1+r.Intn(255)))
	case 2:
		b = append(b, "go/src/compiler/"...)
		for i := 0; i < 1+r.Intn(8); i++ {
			b = append(b, byte(1+r.Intn(255)))
		}
	default:
		b = append(b, byte(1+r.Intn(20)))
		b = append(b, strings.Repeat("k", 1+r.Intn(20))...)
		b = append(b, byte(1+r.Intn(20)))
	}
	return string(append(b, 0))
}
func TestCoalescedSidecarDifferential5015(t *testing.T) {
	count, empty, maxNodes := 0, 0, 0
	for seed := 0; seed < 32; seed++ {
		r := rand.New(rand.NewSource(int64(seed*7919 + 77)))
		set := map[string]bool{}
		for i := 0; i < 160; i++ {
			set[randomKey5015(r, seed%4)] = true
		}
		keys := make([]string, 0, len(set))
		for k := range set {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		a, b := newSidecar(), newSidecar()
		want := map[string]digest{}
		for phase := 0; phase < 48; phase++ {
			var ops []operation
			if phase%12 == 11 {
				for k := range want {
					ops = append(ops, makeOp(k, digest{}, true))
				}
			} else {
				perm := r.Perm(len(keys))
				n := 1 + r.Intn(min(48, len(keys)))
				for _, i := range perm[:n] {
					v := make([]byte, r.Intn(257))
					r.Read(v)
					ops = append(ops, makeOp(keys[i], sha256.Sum256(v), r.Intn(100) < 38))
				}
			}
			for _, o := range ops {
				if o.remove {
					delete(want, o.key)
				} else {
					want[o.key] = o.value
				}
			}
			for _, x := range []*sidecar{a, b} {
				q := slices.Clone(ops)
				r.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
				if e := x.apply(q); e != nil {
					t.Fatal(e)
				}
				rc, e := x.commit()
				if e != nil || rc.discarded != 0 {
					t.Fatal(rc, e)
				}
			}
			f := newSidecar()
			var full []operation
			for k, v := range want {
				full = append(full, makeOp(k, v, false))
			}
			slices.SortFunc(full, func(a, b operation) int { return strings.Compare(a.key, b.key) })
			f.root = f.build(full)
			if _, e := f.commit(); e != nil {
				t.Fatal(e)
			}
			if a.root == nil || b.root == nil || f.root == nil {
				if a.root != nil || b.root != nil || f.root != nil || len(want) != 0 {
					t.Fatal("empty mismatch")
				}
				empty++
			} else if a.root.hash != b.root.hash || a.root.hash != f.root.hash {
				t.Fatal("root mismatch")
			}
			seen, leaves, total, e := a.verify()
			if e != nil {
				t.Fatal(e)
			}
			bs, bl, bt, e := b.verify()
			if e != nil {
				t.Fatal(e)
			}
			fs, fl, ft, e := f.verify()
			if e != nil {
				t.Fatal(e)
			}
			if len(seen) != len(bs) || len(seen) != len(fs) || total != bt || total != ft || len(leaves) != len(want) || len(bl) != len(want) || len(fl) != len(want) {
				t.Fatal("full proof mismatch")
			}
			for k, v := range want {
				if leaves[k] != v || bl[k] != v || fl[k] != v {
					t.Fatal("leaf mismatch")
				}
			}
			if len(a.published) != len(b.published) {
				t.Fatal("retained count")
			}
			for h, n := range a.published {
				if m := b.published[h]; m == nil || string(m.wire) != string(n.wire) {
					t.Fatal("retained identity")
				}
			}
			maxNodes = max(maxNodes, len(seen))
			count++
		}
	}
	t.Logf("batches=%d full_differentials=%d empty=%d max_current_nodes=%d exact=true", count, 2*count, empty, maxNodes)
}
