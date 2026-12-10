from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
# Independent exact variants in the worker, never included in production code.
f='''func (x *dwDcoreWIndex) matchWindow(v *dwDcore_pageView, t []byte, loc int) ([]dwDcoreOp, error) {
	w := x.p.Window
	var ops []dwDcoreOp'''
assert s.count(f)==1
s=s.replace(f,'''func (x *dwDcoreWIndex) matchWindow(v *dwDcore_pageView,t []byte,loc int)([]dwDcoreOp,error){
  return x.matchWindowInto(v,t,loc,nil)
}

func (x *dwDcoreWIndex) matchWindowInto(v *dwDcore_pageView, t []byte, loc int, ops []dwDcoreOp) ([]dwDcoreOp, error) {
	w := x.p.Window''',1)
old='''			v := dwDcore_newPageView(base, bsize, wp.PageSize, wp.CachePages)
			for j := range jobs {
				before := v.Reads
				ops, err := idx.matchWindow(v, j.buf[:j.n], wp.Locality)'''
new='''			v := dwDcore_newPageView(base, bsize, wp.PageSize, wp.CachePages)
            mode:=ma1039Mode.Load()
            var scratch []dwDcoreOp
			for j := range jobs {
				before := v.Reads
                var ops []dwDcoreOp
                var err error
                if mode&2!=0 {ops,err=idx.matchWindowInto(v,j.buf[:j.n],wp.Locality,scratch[:0])} else {ops,err=idx.matchWindow(v,j.buf[:j.n],wp.Locality)}
                if mode&2!=0 {
                  // The window program is never used after j.out is built.
                  // Reset borrowed literals before the job buffer returns to the pool.
                  if err==nil {scratch=ops}
                }'''
assert s.count(old)==1
s=s.replace(old,new,1)
for old in ['''					j.err = err
					close(j.done)''','''						j.err = v.err
						close(j.done)''','''				j.rd = v.Reads - before
				close(j.done)''']:
 # Restrict to the worker to avoid touching unrelated routines.
 a=s.index('func dwDcoreWEncode(');b=s.index('// writeTable',a);r=s[a:b]
 assert r.count(old)==1
 q=old.replace('close(j.done)','if mode&2!=0 {clear(scratch)}\n                close(j.done)')
 s=s[:a]+r.replace(old,q,1)+s[b:]
# On copy-only windows, scratch can be retained; no huge up-front shape assumptions.
old='''func dwDcore_buildFrameProgram(ops []dwDcoreOp) []byte {
	var p []byte'''
assert s.count(old)==1
s=s.replace(old,old+'''
 if ma1039Mode.Load()&4!=0 && len(ops)==1 && ops[0].Base<0 && len(ops[0].Lit)>=4096 {
  n:=len(ops[0].Lit)
  p=make([]byte,0,n+5*(1+(n-1)/dwDcoreLitSplit))
 }
''',1)
a=s.index('func dwDcore_segmentFrame(');b=s.index('// zw2Pack',a)
r=s[a:b];old='''	var dir []byte
	var segs [][]byte'''
assert r.count(old)==1
r=r.replace(old,old+'''
 mode:=ma1039Mode.Load()
 var bodyBytes int
 if mode&1!=0 {
  n:=int(min(512,max(1,1+(tlen-1)/span)))
  segs=make([][]byte,0,n)
  dir=make([]byte,0,n*4)
 }
''',1).replace('''		segs, cur, start = append(segs, p), cur[:0], end''','''		segs, cur, start = append(segs, p), cur[:0], end
        if mode&1!=0 {bodyBytes+=len(p)}''',1)
needle='''	hdr := binary.AppendUvarint(nil, uint64(len(segs)))'''
assert r.count(needle)==1
r=r.replace(needle,''' if mode&1!=0 {
  dirLen:=dwDcore_uvLen(uint64(len(segs)))+len(dir)
  out=make([]byte,0,dwDcore_uvLen(uint64(dirLen))+dirLen+bodyBytes)
  out=binary.AppendUvarint(out,uint64(dirLen))
  out=binary.AppendUvarint(out,uint64(len(segs)))
  out=append(out,dir...)
  units=make([]int64,1,len(segs)+1)
  units[0]=int64(len(out))
  for _,seg:=range segs {out=append(out,seg...);units=append(units,int64(len(seg)))}
  return out,units
 }
'''+needle,1)
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
