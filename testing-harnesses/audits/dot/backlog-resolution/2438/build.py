from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func (x *dwDcoreIndex) MatchLocal(');b=s.index('// ---- DF128:',a);m=s[a:b]
c=s.index('func (x *dwDcoreIndex) bestNear(');e=s.index('// Candidate is one possible',c);f=s[c:e]
old=m
needle='var dc dwDcore_diags'
assert m.count(needle)==1
m=m.replace(needle,needle+'''
	// For a large dense index, pay a private occupancy scan only after this
	// invocation has observed a substantial mostly-empty probe workload and
	// still has enough possible probes ahead. Small/near/stepped paths avoid it.
	var occupied []uint64
	threshold,probes,samples,empty:=0,0,0,0
	if len(x.table)>=1<<20 && len(t)>=1<<20 {threshold=max(32768,len(x.table)>>6)}
''',1)
needle='''				if fn, fback, fbi, foff := x.bestNear(t, i, start, h, hint, loc, &dc);'''
assert m.count(needle)==1
m=m.replace(needle,'''				if threshold>0 {
					probes++
					if probes&63==0 {samples++;slot:=dwDcore_mix64(h)>>x.tshift;if x.table[slot]==0{empty++}}
					if probes==threshold {
						if empty*2>=samples && ((len(t)-i)>>x.nbits)/stride>=2*threshold {
							occupied=make([]uint64,(len(x.table)+63)/64)
							for j,v:=range x.table{if v!=0{occupied[j>>6]|=1<<uint(j&63)}}
						}
						threshold=0
					}
				}
				if fn, fback, fbi, foff := x.bestNear(t, i, start, h, hint, loc, &dc,occupied);''',1)
f2=f.replace('dc *dwDcore_diags) (n, back, bi int, off int64)','dc *dwDcore_diags,occupied []uint64) (n, back, bi int, off int64)',1)
needle='slot := m >> x.tshift'
assert f2.count(needle)==1
f2=f2.replace(needle,needle+'''
	if occupied!=nil && occupied[slot>>6]&(1<<uint(slot&63))==0{return}
''')
s=s[:c]+f2+s[e:]
s=s[:a]+m+s[b:]
assert s.count('x.bestNear(t, i, lo, h, -1, 0, nil)')==1
s=s.replace('x.bestNear(t, i, lo, h, -1, 0, nil)','x.bestNear(t, i, lo, h, -1, 0, nil,nil)',1)
Path(sys.argv[2]).write_text(s)
oracle='package main\n'+old.replace('MatchLocal(', 'stockMatchLocal2438(',1).replace('x.bestNear(', 'x.stockBestNear2438(')+'\n'+f.replace('bestNear(', 'stockBestNear2438(',1)
Path(sys.argv[3]).write_text(oracle)
