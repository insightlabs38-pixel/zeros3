from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1120/src/zeros3.go').read_text()
a=s.index('type repSSRangeBlock struct {')
b=s.index('\n}',a)+2
q=s[a:b]
old='csize, entries, decoded uint32'
assert q.count(old)==1
s=s[:a]+q.replace(old,'csize, amount uint32',1)+s[b:]
a=s.index('func (r *repSSRecipe) rangeBlockAt(')
b=s.index('\n}',a)+2
q=s[a:b]
o='b := &repSSBlockRec{CSize: uint64(v.csize), Entries: v.entries, Decoded: uint64(v.decoded), Trailer: v.trailer, Pred: v.pred}'
assert q.count(o)==1
q=q.replace(o,'''b:=&repSSBlockRec{CSize:uint64(v.csize),Trailer:v.trailer,Pred:v.pred}
 if r.Form==repSSFormBlocks{b.Decoded=uint64(v.amount)}else{b.Entries=v.amount}''',1)
s=s[:a]+q+s[b:]
a=s.index('func repSSTPrepareServing(')
b=s.index('\n}',a)+2
q=s[a:b]
o='b.csize, b.entries, b.decoded = uint32(v.CSize), v.Entries, uint32(v.Decoded)'
assert q.count(o)==1
q=q.replace(o,'''// In portable block form the parser reads a decoded byte length;
  // in record forms it reads an entry count. They are mutually exclusive.
  b.csize=uint32(v.CSize)
  if r.Form==repSSFormBlocks{b.amount=uint32(v.Decoded)}else{b.amount=v.Entries}''',1)
s=s[:a]+q+s[b:]
(p/'src/zeros3.go').write_text(s)
