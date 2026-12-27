from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def extract(name):
 i=s.index('func (x *dwDcoreIndex) '+name+'(');j=s.index('\n}',i)+2;return s[i:j]
best=extract('bestNear')
a=best.replace('bestNear(', 'bestNearBitmap2416(',1).replace('dc *dwDcore_diags)', 'dc *dwDcore_diags, occupied []uint64)',1)
needle='slot := m >> x.tshift'
assert a.count(needle)==1
a=a.replace(needle,needle+'\n    if occupied[slot>>6]&(1<<(slot&63))==0{return}',1)
c=best.replace('bestNear(', 'bestNearCount2416(',1).replace('dc *dwDcore_diags)', 'dc *dwDcore_diags, counts *bitmapCounts2416)',1)
c=c.replace(needle,needle+'\ncounts.calls++;if x.table[slot]==0{counts.firstEmpty++}',1)
match=extract('MatchLocal')
ma=match.replace('MatchLocal(t []byte, loc int)', 'MatchBitmap2416(t []byte, loc int, occupied []uint64)',1).replace('.bestNear(','.bestNearBitmap2416(').replace('loc, &dc)','loc, &dc, occupied)')
mc=match.replace('MatchLocal(t []byte, loc int)', 'MatchCount2416(t []byte, loc int, counts *bitmapCounts2416)',1).replace('.bestNear(','.bestNearCount2416(').replace('loc, &dc)','loc, &dc, counts)')
assert 'loc, &dc, occupied)' in ma and 'loc, &dc, counts)' in mc
Path(sys.argv[2]).write_text('package main\ntype bitmapCounts2416 struct{calls,firstEmpty int64}\n'+'\n'.join([a,c,ma,mc])+'\n')
