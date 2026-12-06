"""Test-only access hooks for authenticated side-descriptor experiments."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func lr58SSTRange(');b=s.index('\n// Port source:',a+1)
x=s[a:b]
x=x.replace('''	var st repSSRangeStats''','''	return lr58SSTSparseRange(w,rec,get,off,n,lim,locate,nil)
}
type lr58Access struct {
	count int
	find func(int64)(int,int64,int64,error)
	block func(int)(*repSSBlockRec,error)
}
func lr58SSTSparseRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off,n int64, lim repSSLimits, locate func(int64)(int,int64,int64),access *lr58Access) (repSSRangeStats,error) {
	var st repSSRangeStats
	nblocks:=len(rec.Blocks)
	if access!=nil{nblocks=access.count}''',1)
i=x.index('if off < 0')
x=x[:i]+x[i:].replace('len(rec.Blocks)','nblocks')
x=x.replace('''if locate != nil {''','''if access!=nil {
		var err error
		first,pos,r0,err=access.find(off)
		if err!=nil{return st,err}
		if first<0||first>nblocks||pos<0||pos>off||r0<0{return st,repSSErrLimit}
	} else if locate != nil {''',1)
x=x.replace('''bl := &rec.Blocks[bi]''','''var bl *repSSBlockRec
		if access!=nil {
			var err error
			bl,err=access.block(bi)
			if err!=nil{return st,err}
		} else { bl=&rec.Blocks[bi] }''',1)
assert 'nblocks := len(rec.Blocks)' in x or 'nblocks:=len(rec.Blocks)' in x
assert 'access.block' in x
p.write_text(s[:a]+x+s[b:])
