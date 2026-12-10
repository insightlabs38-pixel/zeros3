from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr415/src/zeros3.go').read_text()
a=s.index('func lr415SavedRange(')
b=s.index('// Port source:',a)
q=s[a:b]
o='func lr415SavedRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits, starts, entries []int64) (repSSRangeStats, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
 return lr416SparseRange(w,rec,get,off,n,lim,starts,entries,nil)
}
func lr416SparseRange(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits,starts,entries []int64,idx *lr416Index)(repSSRangeStats,error){
''',1)
a2=q.index('if len(starts) !=')
b2=q.index('cur := &repSScursor',a2)
orig=q[a2:b2]
orig=orig.replace('first := sort.Search','first = sort.Search')
q=q[:a2]+'''var first int
    var pos, sparseEntry int64
    if idx!=nil {
       first,pos,sparseEntry=idx.seek(rec,off)
    }else{
'''+orig+''' pos=starts[first]
    }
    '''+q[b2:]
o='if len(entries) == len(rec.Blocks)+1 {'
assert q.count(o)==1
q=q.replace(o,'if idx!=nil{r0=sparseEntry}else '+o,1)
o='pos := starts[first]'
assert q.count(o)==1
q=q.replace(o,'',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
