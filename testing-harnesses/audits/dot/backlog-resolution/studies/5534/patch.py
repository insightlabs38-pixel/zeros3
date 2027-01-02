from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('type repSSIndexed struct {');b=s.index('// retained is the memory',a)
old=s[a:b]
new='''type repSSIndexed struct {
 rec *repSSRecipe
 small []uint32 // contiguous starts, before, groups; only after exact prefix checks
 wide []int64
}
func (x *repSSIndexed) at(i int) int64 { if x.small!=nil {return int64(x.small[i])};return x.wide[i] }
func (x *repSSIndexed) start(i int) int64 {return x.at(i)}
func (x *repSSIndexed) before(i int) int64 {return x.at(len(x.rec.Blocks)+1+i)}
func (x *repSSIndexed) group(i int) int64 {return x.at(2*(len(x.rec.Blocks)+1)+i)}
func repSSIndex(rec *repSSRecipe) *repSSIndexed {
 if rec.Size<0||rec.Size>math.MaxUint32{return repSSIndexWide(rec)}
 blocks:=len(rec.Blocks)+1;groups:=2*blocks
 x:=&repSSIndexed{rec:rec,small:make([]uint32,groups+len(rec.Groups)+1)}
 for i,b:=range rec.Blocks {
  if b.CSize>math.MaxUint32-repSStrailerLen{return repSSIndexWide(rec)}
  start:=uint64(x.small[i])+b.CSize+repSStrailerLen
  before:=uint64(x.small[blocks+i])+uint64(b.Entries)
  if start>math.MaxUint32||before>math.MaxUint32{return repSSIndexWide(rec)}
  x.small[i+1],x.small[blocks+i+1]=uint32(start),uint32(before)
 }
 for i,k:=range rec.Groups{
  n:=uint64(x.small[groups+i])+uint64(k)
  if n>math.MaxUint32{return repSSIndexWide(rec)}
  x.small[groups+i+1]=uint32(n)
 }
 return x
}
func repSSIndexWide(rec *repSSRecipe)*repSSIndexed{
 blocks:=len(rec.Blocks)+1;groups:=2*blocks
 x:=&repSSIndexed{rec:rec,wide:make([]int64,groups+len(rec.Groups)+1)}
 for i,b:=range rec.Blocks{
  x.wide[i+1]=x.wide[i]+int64(b.CSize)+repSStrailerLen
  x.wide[blocks+i+1]=x.wide[blocks+i]+int64(b.Entries)
 }
 for i,k:=range rec.Groups{x.wide[groups+i+1]=x.wide[groups+i]+int64(k)}
 return x
}

'''
s=s[:a]+new+s[b:]
a=s.index('func (x *repSSIndexed) retained(');b=s.index('// repSSdecodeIndexed',a);f=s[a:b]
needle='8*int64(len(x.starts)+len(x.before)+len(x.groups))';assert f.count(needle)==1
f=f.replace(needle,'4*int64(cap(x.small))+8*int64(cap(x.wide))');s=s[:a]+f+s[b:]
a=s.index('func repSSdecodeIndexed(');b=s.index('\nfunc ',a+10);f=s[a:b]
f=f.replace('\tstarts := x.starts\n','').replace('starts[i+1]','x.start(i+1)').replace('x.before[first]','x.before(first)').replace('x.groups[i+1]','x.group(i+1)').replace('x.groups[g]','x.group(g)').replace('starts[first]','x.start(first)')
assert ' starts[' not in f and 'x.before['not in f and 'x.groups['not in f
s=s[:a]+f+s[b:];p.write_text(s)
