from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
bounded=(p.parent/'ma919/source/zeros3.go').read_text()
name='func unmarshalCAR('
end='type repCARDecoder'
a=s.index(name);b=s.index(end,a);i=bounded.index(name);j=bounded.index(end,i)
assert '32768' in bounded[i:j]
s=s[:a]+bounded[i:j]+s[b:]
a=s.index('func carOf(');b=s.index('// block returns a ref',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
f('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma920Cold.Load() {')
f('buf := append([]byte(nil), head...)','''var buf []byte
 if ma920Mode.Load()!=0 {
  hint:=int64(len(head))+int64(len(tail))
  for _,m:=range c.Rep.Members{
    if m.Size<0||hint>8<<20||m.Size>(8<<20)-hint {hint=0;break}
    hint+=m.Size
  }
  if hint>=128<<10 && hint<=8<<20 {buf=make([]byte,0,int(hint));ma920Hints.Add(1)}
 }
 buf=append(buf,head...)''')
s=s[:a]+r+s[b:]
a=s.index('func (rep *carRep) buildDerivedIndex() []byte {')
b=s.index('\n',a)
s=s[:b]+'\n ma920Indexes.Add(1)'+s[b:]
# Keep lazy-only behavior in every arm, as in MA914, so the tested body
# estimate is not dominated by an unrelated unused derived index.
a=s.index('func carReadRange(');b=s.index('// encodeCAR',a)
r=s[a:b]
f('var pre, idx []byte','var pre []byte')
f('\n\t\tidx = rep.indexBytesOrRebuilt()','')
f('if err := emit(idx); err != nil {\n\t\t\treturn err\n\t\t}', 'if pos<end && rep.v2 { if err:=emit(rep.indexBytesOrRebuilt());err!=nil{return err} }')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
