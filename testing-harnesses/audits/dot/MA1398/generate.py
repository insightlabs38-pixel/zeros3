from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='type packCompressor struct {'
assert s.count(a)==1
s=s.replace(a,'''var ma1398Use atomic.Bool
var ma1398Track atomic.Bool
var ma1398Opens atomic.Int64

'''+a+'\n ma1398ReadLocal bool')
i=s.index('func (s *Store) carryLivePacksOnce(')
a='comp := newBlockCompressor(enc.Compress, enc.BlockLog)'
j=s.index(a,i)+len(a)
s=s[:j]+'''
 if comp!=nil {comp.ma1398ReadLocal=enc.isolate&&!enc.verifiedRaw&&ma1398Use.Load()}
'''+s[j:]
a='func openPack('
i=s.index(a)
j=s.index('{',i)
s=s[:j+1]+'''
 if ma1398Track.Load(){ma1398Opens.Add(1)}
'''+s[j+1:]
i=s.index('func (s *Store) stageRecordsParallel(')
j=s.index('// publishPack verifies',i)
t=s[i:j]
a='''	prepare := func(lo, hi int) []stagedRecord {'''
assert t.count(a)==1
t=t.replace(a,'''    type ma1398Worker struct {comp *packCompressor; h *packHandles}
'''+a)
a='''parallelForState(hi-lo, workers, 1, func() *packCompressor {
			if tmpl == nil {
				return nil
			}'''
b='''parallelForState(hi-lo, workers,1,func()ma1398Worker{
            if tmpl==nil{return ma1398Worker{}}'''
assert t.count(a)==1
t=t.replace(a,b)
a='''			return c
		}, func(c *packCompressor) {
			if c != nil {'''
b='''            var h *packHandles
            if tmpl.ma1398ReadLocal{h=&packHandles{}}
            return ma1398Worker{c,h}
        },func(worker ma1398Worker){
            if worker.h!=nil{worker.h.close()}
            c:=worker.comp
			if c != nil {'''
assert t.count(a)==1
t=t.replace(a,b)
a='''}, func(comp *packCompressor, k int) {
			r := &out[k]'''
b='''},func(worker ma1398Worker,k int){
            comp:=worker.comp
			r := &out[k]'''
assert t.count(a)==1
t=t.replace(a,b)
a='r.data, r.err = read(batch[lo+k].sum)'
assert t.count(a)==1
t=t.replace(a,'''if worker.h!=nil{
                r.data,r.err=s.casReadH(batch[lo+k].sum,nil,worker.h)
            }else{r.data,r.err=read(batch[lo+k].sum)}''')
s=s[:i]+t+s[j:]
(p/'src/zeros3.go').write_text(s)
