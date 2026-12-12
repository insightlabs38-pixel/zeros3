from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func parsePackBlocksCodec(');z=s.index('// decodeBlock decodes',a);q=s[a:z]
head='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert q.count(head)==1
q=q.replace(head,head+'''
 return ma2195ParseBlockTable(codec,stored,storedLen,logical,nil,0,0)
}

type ma2195Span struct { lo, hi int64 }

func ma2195ParseBlockTable(codec byte, stored []byte, storedLen int, logical uint32, span *ma2195Span, lo, hi int64) (packBlocks, error) {''')
q=q.replace('b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)','''first,last := 0,0
 if span==nil {
  b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)
 } else {
  if lo<0 || lo>=hi || hi>int64(logical) {return b,errNoSpan}
  first,last=int(lo>>b.log),int((hi-1)>>b.log)
 }''')
q=q.replace('b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off','''if span==nil {
  b.lens[i], b.sums[i], b.offs[i] = l,[32]byte(e[4:36]),off
 } else {
  if i==first {span.lo=int64(off)}
  if i==last {span.hi=int64(off)+int64(l&^packBlockRaw)}
 }''')
assert 'first,last=int' in q and 'span.hi=' in q
s=s[:a]+q+s[z:]
a=s.index('func (st *packState) remoteSpanRange(');z=s.index('// readRemoteSpan',a);q=s[a:z]
needle='blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)'
assert q.count(needle)==1
q=q.replace(needle,'''if ma2195Mode.Load()&2!=0 {
   ma2195Lean.Add(1)
   var span ma2195Span
   if _,err := ma2195ParseBlockTable(loc.codec,e.data,int(loc.stored),loc.logical,&span,lo,hi);err!=nil{return 0,0,false}
   return o+span.lo,o+span.hi,true
  }
  ma2195Materialized.Add(1)
  '''+needle)
extra='var ma2195Mode atomic.Int32\nvar ma2195Skipped, ma2195Materialized, ma2195Lean atomic.Int64\n\n'
s=s[:a]+extra+q+s[z:]
needle='''if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {'''
assert s.count(needle)==1
s=s.replace(needle,'''var off,end int64
   var ok bool
   partial:=lo>0 || hi<length
   if partial || ma2195Mode.Load()&1==0 {
    off,end,ok=m.pr.st.remoteSpanRange(loc,b,lo,hi)
   } else {ma2195Skipped.Add(1)}
   if ok && partial {''')
p.write_text(s)
