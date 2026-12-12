from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type packBlocks struct');z=s.index('func (b *packBlocks) size()',a);q=s[a:z].replace('type packBlocks struct {','type packBlocks struct {\n base int')
s=s[:a]+q+s[z:]
a=s.index('func parsePackBlocksCodec(');z=s.index('// decodeBlock decodes',a);q=s[a:z]
sig='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
 return ma2205ReadBlockTable(codec,stored,storedLen,logical,0,0)
}

func ma2205ReadBlockTable(codec byte, stored []byte, storedLen int, logical uint32, lo,hi int64) (packBlocks,error) {''')
old='b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
assert q.count(old)==1
q=q.replace(old,'''first,stop:=0,n
 if lo<hi {
  if lo<0||hi>int64(logical){return b,errNoSpan}
  first,stop=int(lo>>b.log),int((hi-1)>>b.log)+1
 }
 b.base=first
 width:=stop-first
 b.lens, b.sums, b.offs = make([]uint32, width), make([][32]byte, width), make([]int, width)''')
old='b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off'
assert q.count(old)==1
q=q.replace(old,'''if i>=first&&i<stop {
  j:=i-first
  b.lens[j],b.sums[j],b.offs[j]=l,[32]byte(e[4:36]),off
 }''')
s=s[:a]+q+s[z:]
a=s.index('func (b *packBlocks) decodeBlock(');z=s.index('\nfunc ',a+6);q=s[a:z]
assert 'b.lens[i]' in q and 'b.sums[i]' in q
q=q.replace('b.lens[i]','b.lens[i-b.base]').replace('b.sums[i]','b.sums[i-b.base]')
s=s[:a]+q+s[z:]
a=s.index('func (st *packState) decodeSpan(');z=s.index('// packWindows caches',a);q=s[a:z]
for expr in ('b.offs[first]','b.offs[last]','b.lens[last]','b.offs[i]','b.lens[i]'):
 q=q.replace(expr,expr[:-1]+'-b.base]')
s=s[:a]+q+s[z:]
a=s.index('func (st *packState) readRemoteSpan(');z=s.index('// remotePlan collects',a);q=s[a:z]
old='blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)'
assert q.count(old)==1
q=q.replace(old,'''var blk packBlocks
  var err error
  if ma2205Mode.Load(){
   blk,err=ma2205ReadBlockTable(loc.codec,e.data,int(loc.stored),loc.logical,off,end)
  }else{
   blk,err=parsePackBlocksCodec(loc.codec,e.data,int(loc.stored),loc.logical)
  }
  ma2205Kept.Add(int64(len(blk.lens)))
  ma2205LogicalRows.Add(int64((int(loc.logical)+(1<<blk.log)-1)>>blk.log))''')
p.write_text(s[:a]+'''var ma2205Mode atomic.Bool
var ma2205Kept, ma2205LogicalRows atomic.Int64
'''+q+s[z:])
