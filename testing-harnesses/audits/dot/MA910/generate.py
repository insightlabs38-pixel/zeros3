from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type carRep struct {')
b=s.index('// encodeCAR',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
f('idxMemo []byte','idxMemo []byte\n parsedSize int64\n sectionBase []int64\n sectionStride int')
f('return int64(len(binary.AppendUvarint(nil, uint64(cl+r.length)))) + cl + r.length','return int64((bits.Len64(uint64(cl+r.length)|1)+6)/7)+cl+r.length')
f('func (rep *carRep) payloadSize() int64 {','func (rep *carRep) payloadSize() int64 {\n if rep.parsedSize!=0{return rep.parsedSize}')
f('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma910Cold.Load() {')
f('if v, ok := cache.getDerived(c.ID).(*carRep); ok {','id:=c.ID\n id[0] ^= byte(ma910Mode.Load())\n if v, ok := cache.getDerived(id).(*carRep); ok {')
f('cache.putDerived(c.ID, rep, int64(len(rep.refs))*96+int64(len(rep.header))+int64(len(rep.indexBytes))+1024)','cache.putDerived(id, rep, int64(len(rep.refs))*96+int64(len(rep.header))+int64(len(rep.indexBytes))+1024+int64(8*cap(rep.sectionBase)))')
old='for i := uint64(0); i < n; i++ {\n\t\tvar r carRef'
f(old,'''sizeEnabled:=rep.v2 && len(rep.hdrExact)==0
 if sizeEnabled {
 rep.parsedSize=int64((bits.Len64(uint64(len(rep.header))|1)+6)/7+len(rep.header))
 if n>=4096 {
   rep.sectionStride=[4]int{0,64,256,1024}[ma910Mode.Load()]
   if rep.sectionStride!=0 { rep.sectionBase=make([]int64,0,(int(n)+rep.sectionStride-1)/rep.sectionStride) }
 }
 }
 for i := uint64(0); i < n; i++ {
  var r carRef''')
k=r.index('func unmarshalCAR(')
q=r[k:];old='rep.refs = append(rep.refs, r)'
assert q.count(old)==1
q=q.replace(old,'''if sizeEnabled {
 if rep.sectionStride>0 && int(i)%rep.sectionStride==0{rep.sectionBase=append(rep.sectionBase,rep.parsedSize)}
 rep.parsedSize+=rep.sectionLen(&r)
 }
  '''+old)
r=r[:k]+q
k=r.index('func carReadRange(');base,r=r[:k],r[k:]
f('var pre, idx []byte','var pre []byte')
f('\n\t\tidx = rep.indexBytesOrRebuilt()','')
f('if err := emit(idx); err != nil {\n\t\t\treturn err\n\t\t}', 'if rep.v2&&pos<end{if err:=emit(rep.indexBytesOrRebuilt());err!=nil{return err}}')
f('var buf []byte\n\tfor i := range rep.refs {','''var buf []byte
 start:=0
 offsetBase:=int64(len(pre))
 if len(rep.sectionBase)>0 && off>=pos {
   target:=off-offsetBase
   j:=sort.Search(len(rep.sectionBase),func(j int)bool{return rep.sectionBase[j]>target})-1
   if j>=0{start=j*rep.sectionStride;pos=offsetBase+rep.sectionBase[j]}
   if target>=rep.parsedSize {start=len(rep.refs);pos=offsetBase+rep.parsedSize}
 }
 walked:=int64(0);defer func(){ma910Walks.Add(walked);ma910Retained.Store(int64(len(rep.sectionBase))*8)}()
 for i := start; i<len(rep.refs);i++ {walked++''')
(p/'src/zeros3.go').write_text(s[:a]+base+r+s[b:])
