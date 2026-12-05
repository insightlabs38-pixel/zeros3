"""Compute 1 KiB dictionary-window counts without materializing cover sets."""
from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (x *xdDictIndex) window(');b=s.index('\tif best == 0 {',a)
p=s[a:b]
beg=p.index('\tby :=');end=p.index('\tnb :=',beg)
p=p[:beg]+'''	score := make(map[xdBlockKey]int)
	for _, g := range need {
		last := xdBlockKey{-1, -1}
		for _, v := range x.pos[g] {
			k := xdBlockKey{int(v >> 28), int64(v&(1<<28-1)) / block}
			if k != last {
				score[k]++
				last = k
			}
		}
	}
'''+p[end:]
if mode=='rolling':
 q=p.index('\tfor k := range score')
 p=p[:q]+'''	keys := make([]xdBlockKey, 0, len(score))
	for k := range score { keys = append(keys, k) }
	slices.SortFunc(keys, func(a, b xdBlockKey) int {
		if a.base != b.base { return a.base-b.base }
		return int(a.blk-b.blk)
	})
	const infinity = int64(math.MaxInt64)
	for b := 0; b < len(keys); {
		e := b+1
		for e < len(keys) && keys[e].base == keys[b].base { e++ }
		l, r, sum := b, b, 0
		i, j := b, b
		for j<e && keys[j].blk-nb+1 < 0 {j++}
		for i<e || j<e {
			left, right := infinity, infinity
			if i<e {left=keys[i].blk}
			if j<e {right=keys[j].blk-nb+1}
			st:=min(left,right)
			if st==left {i++}
			if st==right {j++}
			for l<r && keys[l].blk<st {sum-=score[keys[l]]; l++}
			for r<e && keys[r].blk<st {r++; l++}
			for r<e && keys[r].blk<st+nb {sum+=score[keys[r]]; r++}
			// Bases and starts are already ascending, retaining the old stable tie.
			if sum>best{best,bk=sum,xdBlockKey{keys[b].base,st}}
		}
		b=e
	}
'''
elif mode!='counts':
 raise ValueError(mode)
Path(dst).write_text(s[:a]+p+s[b:])
