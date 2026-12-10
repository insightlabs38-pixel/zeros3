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
f('idxMemo []byte','idxMemo []byte\n parsedSize int64')
f('return int64(len(binary.AppendUvarint(nil, uint64(cl+r.length)))) + cl + r.length','if ma908Mode.Load() & 1 != 0 {return ma908UvarintLen(uint64(cl+r.length))+cl+r.length}\n return int64(len(binary.AppendUvarint(nil, uint64(cl+r.length)))) + cl + r.length')
f('func (rep *carRep) payloadSize() int64 {','func (rep *carRep) payloadSize() int64 {\n if ma908Mode.Load() & 2 != 0 && rep.parsedSize!=0 {return rep.parsedSize}\n ma908Scans.Add(1)')
f('n := int64(len(binary.AppendUvarint(nil, uint64(len(rep.header))))) + int64(len(rep.header))','n := int64(len(binary.AppendUvarint(nil, uint64(len(rep.header))))) + int64(len(rep.header))\n if ma908Mode.Load() & 1 != 0 {n=ma908UvarintLen(uint64(len(rep.header)))+int64(len(rep.header))}')
f('func (rep *carRep) buildDerivedIndex() []byte {','func (rep *carRep) buildDerivedIndex() []byte {\n ma908Indexes.Add(1)')
f('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma908Cold.Load() {')
k=r.index('func carOf(')
tail=r[k:]
tail=tail.replace('if v, ok := cache.getDerived(c.ID).(*carRep); ok {','id:=c.ID\n  id[0] ^= byte(ma908Mode.Load())\n  if v, ok := cache.getDerived(id).(*carRep); ok {',1).replace('cache.putDerived(c.ID, rep,','cache.putDerived(id, rep,',1)
r=r[:k]+tail
old='for i := uint64(0); i < n; i++ {\n\t\tvar r carRef'
f(old,'''sizeEnabled:=rep.v2 && len(rep.hdrExact)==0 && ma908Mode.Load()&2!=0
 if sizeEnabled {rep.parsedSize=ma908UvarintLen(uint64(len(rep.header)))+int64(len(rep.header))}
 for i := uint64(0); i < n; i++ {
  var r carRef''')
k=r.index('func unmarshalCAR(')
q=r[k:];old='rep.refs = append(rep.refs, r)'
assert q.count(old)==1
q=q.replace(old,'''if sizeEnabled {n:=rep.cidLen(&r)+r.length;rep.parsedSize+=ma908UvarintLen(uint64(n))+n}
  '''+old)
r=r[:k]+q
(p/'src/zeros3.go').write_text(s[:a]+r+'func ma908UvarintLen(u uint64) int64 { return int64((bits.Len64(u | 1) + 6) / 7) }\n\n'+s[b:])
