from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='''		slices.SortStableFunc(sel, func(a, b packUsage) int {
			return cmp.Compare(b.benefit(), a.benefit())
		})
		res.PacksDeferred = len(sel) - opt.MaxSourcePacks
		sel = sel[:opt.MaxSourcePacks]'''
assert s.count(old)==1
s=s.replace(old,'''		res.PacksDeferred = len(sel) - opt.MaxSourcePacks
		sel = selectRepackTop(sel, opt.MaxSourcePacks)''')
helper='''// selectRepackTop keeps the exact stable benefit order. For a small
// quota in a wide inventory, rank only the winners and copy out their
// descriptors so the result does not retain the original wide slice.
// The caller supplies 0 < limit < len(in).
func selectRepackTop(in []packUsage, limit int) []packUsage {
	if len(in) < 256 || limit > len(in)/8 {
		slices.SortStableFunc(in, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
		return in[:limit]
	}
	type rank struct {
		i int
		b int64
	}
	less := func(a, b rank) bool { return a.b < b.b || a.b == b.b && a.i > b.i }
	h := make([]rank, limit)
	for i := range h {
		h[i] = rank{i, in[i].benefit()}
	}
	down := func(i int) {
		for {
			l := 2*i+1
			if l >= len(h) { return }
			if l+1 < len(h) && less(h[l+1], h[l]) { l++ }
			if !less(h[l], h[i]) { return }
			h[l], h[i] = h[i], h[l]
			i = l
		}
	}
	for i := len(h)/2-1; i >= 0; i-- { down(i) }
	for i := limit; i < len(in); i++ {
		if b := in[i].benefit(); b > h[0].b {
			// A later equal score cannot beat an earlier one.
			h[0] = rank{i,b}
			down(0)
		}
	}
	slices.SortFunc(h, func(a,b rank) int {
		if a.b != b.b { return cmp.Compare(b.b,a.b) }
		return cmp.Compare(a.i,b.i)
	})
	out := make([]packUsage,len(h))
	for i,r := range h { out[i] = in[r.i] }
	return out
}

'''
i=s.index('// consolidateSmallPacks adds')
s=s[:i]+helper+s[i:]
Path(sys.argv[2]).write_text(s)
