#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
p=a.index('// postings returns the contents holding fingerprint h, ascending.')
q=a.index('func rsHolds',p)
old=a[p:q]
new=old.replace('''func (x *rsIndex) postings(h uint64) []int32 {
	lo, hi :=''', '''func (x *rsIndex) postings(h uint64) []int32 {
	lo, hi := x.postingBounds(h)
	return x.nodes[lo:hi]
}

// postingBounds exposes the portable position range of the same fingerprint
// list. Both endpoints came from the index's exact uint32 directory.
func (x *rsIndex) postingBounds(h uint64) (int,int) {
	lo, hi :=''')
assert new.count('return x.nodes[i:k]')==1
new=new.replace('return x.nodes[i:k]','return i,k')
b=a[:p]+new+a[q:]
p=b.index('func (x *rsIndex) rank(v int32')
q=b.index('func (c *rsCand) weight',p)
old=b[p:q]
assert old.count('pl := make([][]int32, len(tf))')==1
s=old.replace('pl := make([][]int32, len(tf))','pl := make([][2]uint32, len(tf))')
s=s.replace('''		ps := x.postings(f.h)
		pl[i] = ps''','''		lo, hi := x.postingBounds(f.h)
		ps := x.nodes[lo:hi]
		pl[i] = [2]uint32{uint32(lo),uint32(hi)}''')
s=s.replace('rsHolds(pl[i], u)','rsHolds(x.nodes[pl[i][0]:pl[i][1]], u)')
assert 'rsHolds(pl[i]' not in s and s!=old
Path(sys.argv[2]).write_text(b[:p]+s+b[q:])
