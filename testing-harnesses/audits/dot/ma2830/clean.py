#!/usr/bin/env python3
from pathlib import Path
import sys
a, tests, diagnostic, testbase=sys.argv[1:]
s=Path(diagnostic).read_text()
i=s.index('func (st *packState) ma2826RetireOrdinals(')
j=s.index('func (st *packState) ma2828Grouped(',i)
k=s.index('func (st *packState) ma2828Indexed(',j)
l=s.index('func (st *packState) ma2826StockOrdinals(',k)
m=s.index('\n}\n',l)+3
grouped=s[j:k].replace('ma2828Grouped(', 'maintRetireOrdinals(',1)
guard='''	// Keep tiny plans on the direct search. For larger ones, a single
	// descriptor scan against per-tier IDs avoids per-descriptor hashing.
	if len(doomed)<8 || len(st.packs)<4096 {
		return st.maintRetireDirect(retired,doomed)
	}
'''
grouped=grouped.replace('[]int32 {\n','[]int32 {\n'+guard,1)
grouped=grouped.replace('ma2826StockOrdinals','maintRetireDirect')
grouped=grouped.replace('if n==0{return nil}', '''if n==0{return nil}
	if n<=2 {return st.maintRetireDirect(retired,doomed)}''')
direct=s[l:m].replace('ma2826StockOrdinals','maintRetireDirect')
s=s[:i]+grouped+direct+s[m:]
s=s.replace('st.ma2826RetireOrdinals(&s.retire, carry.doomed)', 'st.maintRetireOrdinals(&s.retire, carry.doomed)')
assert 'ma2826' not in s and 'ma2828' not in s
Path(a).write_text(s)
base=Path(testbase).read_text()
base=base[:base.index('func TestMA2826Costs(')]
base=base.replace('\n\t"runtime"', '').replace('ma2826StockOrdinals','maintRetireDirect').replace('ma2826RetireOrdinals','maintRetireOrdinals')
base += '''
func TestMA2830DenseGuard(t *testing.T) {
	for _,n:=range []int{4095,4096,16384,65536} {
		for _,d:=range []int{0,1,2,7,8,23,32,128} {
			ma2826Check(t,n,d)
		}
	}
}
'''
Path(tests).write_text(base)
