package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// f12PriceStore is a store of fams key families (two keys, two versions of a
// 32 KiB text each) in the default raw direct packs.
func f12PriceStore(t *testing.T, fams int) *Store {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	for f := range fams {
		base := b5Text(uint64(9100+f), 32<<10)
		for k := range 2 {
			v := b5Mutate(base, uint64(f*10+k), 4)
			for ver := range 2 {
				v = b5Mutate(v, uint64(f*100+k*10+ver), 3)
				_, err := s.PutObject("b", fmt.Sprintf("fam%05d/k%d", f, k), v, "text/plain", nil)
				mustOK(t, err)
			}
		}
	}
	return s
}

// f12PlanSig is everything a plan decides and prices.
func f12PlanSig(t *testing.T, rep OptimizeReport) string {
	t.Helper()
	b, err := json.Marshal(struct {
		Changes                   []OptimizeChange
		CDCOnly, Current, Planned OptimizeState
		Nodes, Options            int
	}{rep.Changes, rep.CDCOnly, rep.Current, rep.Planned, rep.Nodes, rep.Options})
	mustOK(t, err)
	var v any
	mustOK(t, json.Unmarshal(b, &v))
	b, err = json.Marshal(f12Round(v))
	mustOK(t, err)
	return string(b)
}

// f12Round rounds every number to 12 significant digits: summed float
// estimates differ in their last bits from run to run even without the memo.
func f12Round(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = f12Round(e)
		}
	case []any:
		for i, e := range x {
			x[i] = f12Round(e)
		}
	case float64:
		return strconv.FormatFloat(x, 'g', 12, 64)
	}
	return v
}

func f12SetPriceMemo(s *Store, entries int) func() {
	old := chunkPriceMemoEntries
	chunkPriceMemoEntries = entries
	s.prices.mu.Lock()
	s.prices.cur, s.prices.old = nil, nil
	s.prices.mu.Unlock()
	return func() { chunkPriceMemoEntries = old }
}

// TestF12PriceMemoPlansIdentical: the price memo changes no plan or price,
// whole-store or scoped, cold or warm, with or without generation turnover.
func TestF12PriceMemoPlansIdentical(t *testing.T) {
	ctx := context.Background()
	s := f12PriceStore(t, 24)
	whole := defaultServeOptimizePolicy()
	whole.Apply = false
	scoped := whole
	scoped.scopes = []optScope{{Bucket: "b", Prefix: "fam00003/"}, {Bucket: "b", Prefix: "fam00017/"}}
	check := func(stage string) {
		for _, pc := range []struct {
			name string
			pol  OptimizePolicy
		}{{"whole", whole}, {"scoped", scoped}} {
			var sigs []string
			for _, entries := range []int{0, 0, 1 << 17, 1 << 17, 3} {
				restore := f12SetPriceMemo(s, entries)
				for range 1 + min(entries, 1) { // a memo run twice: cold, then warm
					rep, err := s.AuthorityOptimize(ctx, pc.pol)
					mustOK(t, err)
					sigs = append(sigs, f12PlanSig(t, rep))
				}
				restore()
			}
			for i, sg := range sigs[1:] {
				if sg != sigs[0] {
					t.Fatalf("%s %s: plan %d differs from the memo-off plan:\n%s\nvs\n%s", stage, pc.name, i+1, sg, sigs[0])
				}
			}
		}
	}
	check("initial")
	apply := defaultServeOptimizePolicy()
	apply.WorkBudget = 0
	_, err := s.AuthorityOptimize(ctx, apply)
	mustOK(t, err)
	_, err = s.PutObject("b", "fam00003/k0", b5Mutate(b5Text(9103, 32<<10), 5, 5), "text/plain", nil)
	mustOK(t, err)
	check("after apply and a new version")
}

func f12ReadBytes() int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "rchar: "); ok {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return -1
}

// TestF12ScopedSliceReusesPrices: a repeated slice scoped to one family no
// longer re-reads the rest of the store to price its chunks.
func TestF12ScopedSliceReusesPrices(t *testing.T) {
	ctx := context.Background()
	s := f12PriceStore(t, 64)
	pol := defaultServeOptimizePolicy()
	pol.scopes = []optScope{{Bucket: "b", Prefix: "fam00000/"}}
	slice := func() int64 {
		r0 := f12ReadBytes()
		_, err := s.AuthorityOptimize(ctx, pol)
		mustOK(t, err)
		return f12ReadBytes() - r0
	}
	restore := f12SetPriceMemo(s, 0)
	slice()
	off := slice()
	restore()
	defer f12SetPriceMemo(s, chunkPriceMemoEntries)()
	slice() // fills the memo
	on := slice()
	t.Logf("second scoped slice read %d bytes without the memo, %d with it", off, on)
	if off < 0 || on*4 > off {
		t.Fatalf("scoped slice still reads the store: %d bytes with the memo vs %d without", on, off)
	}
}
