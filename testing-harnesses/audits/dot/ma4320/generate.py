from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index('func (s *Store) ListObjectsV2(')
z=s.index('// =============================================================================',a)
f=s[a:z]
f=f.replace('var lastGroup, last []byte','var lastGroup, last []byte\n\tvar lastKey,lastGroupKey string\n\tremember:=ma4320Mode.Load()&1!=0\n\tseekFast:=ma4320Mode.Load()&2!=0')
f=f.replace('haveGroup && bytes.Equal(cp, lastGroup)', 'haveGroup && ((!remember && bytes.Equal(cp,lastGroup)) || (remember && nsCmpBS(cp,lastGroupKey)==0))')
f=f.replace('view.seek(nsKey(bucket, end))','if seekFast {view.ma4320SeekForward(nsKey(bucket,end))} else {view.seek(nsKey(bucket,end))}')
f=f.replace('page.commonPrefixes = append(page.commonPrefixes, string(cp))\n\t\t\t\tlastGroup = append(lastGroup[:0], cp...)','k:=string(cp)\n\t\t\t\tpage.commonPrefixes = append(page.commonPrefixes, k)\n\t\t\t\tif remember {lastGroupKey=k} else {lastGroup = append(lastGroup[:0], cp...)}')
f=f.replace('last = append(last[:0], cp...)','if remember {lastKey=k} else {last = append(last[:0], cp...)}')
f=f.replace('last = append(last[:0], key...)','if remember {lastKey=k} else {last = append(last[:0], key...)}')
f=f.replace('page.lastConsumedKey = string(last)','if remember {page.lastConsumedKey=lastKey} else {page.lastConsumedKey=string(last)}')
assert f.count('view.ma4320SeekForward')==1 and f.count('lastKey=k')==2
f+='''
// ma4320SeekForward only handles monotone delimiter seeks. Every
// source stays at a candidate already >= k or advances as usual.
func(v *nsView[V]) ma4320SeekForward(k string) {
	it:=v.base
	if it.err!=nil || v.err!=nil {return}
	if it.ok && nsCmpBS(it.key,k)<0 {
		if it.t.pageFor(k)!=it.pg {
			v.base=it.t.iter(k)
		} else {
			it.pos,it.err=it.page.startFor(k)
			it.key=it.key[:0]
			if it.err!=nil {it.ok=false;return}
			for it.step() {
				if nsCmpBS(it.key,k)>=0 {break}
			}
			if !it.ok&&it.err==nil {it.advancePage()}
		}
	}
	for _,l:=range v.layers {if l.valid() && l.cur().k<k {l.seek(k)}}
}

'''
q.write_text(s[:a]+f+s[z:])
