from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a));s=s.replace(a,b)
rep('failWrite  func() error // for tests\n}', 'failWrite  func() error // for tests\n dictionaryMemo5424 bool\n dictionaryHits5424, dictionaryMisses5424 int64\n}')
rep('type sqlToBag struct {\n','type sqlToBag struct {\n dictionaryBatch5424 *RelBatch\n')
rep('func (a *sqlToBag) close()            { a.in.Close() }','func (a *sqlToBag) close() {a.dictionaryBatch5424=nil;a.in.Close()}')
rep('func (a *sqlToBag) next() (*bagBatch, error) {\n\tb, err := a.in.Next(a.x.ctx)','func (a *sqlToBag) next() (*bagBatch, error) {\n\tb, err := a.in.Next(a.x.ctx)\n a.dictionaryBatch5424=b')
rep('type bagGroup struct {\n','type bagGroup struct {\n dictionaryMemo5424 *dictionaryMemo5424\n')
rep('func (g *bagGroup) shut() {\n','func (g *bagGroup) shut() {\n if g.dictionaryMemo5424!=nil{g.dictionaryMemo5424.close();g.dictionaryMemo5424=nil}\n')
rep('func (t *bagGroups) find(key []byte, more int) (p *bagTablePart, state []byte, fresh bool, err error) {\n\th := t.m.hash(key, t.level)','func (t *bagGroups) find(key []byte, more int) (p *bagTablePart, state []byte, fresh bool, err error) {\n return t.findHashed5424(key,t.m.hash(key,t.level),more)\n}\nfunc (t *bagGroups) findHashed5424(key []byte,h uint64, more int) (p *bagTablePart, state []byte, fresh bool, err error){')
a='r := b.at(i)\n\t\t\tkey := g.keyBytes(b, r)\n\t\t\tmore := 0'
rep(a,'r := b.at(i)\n key,h,memo:=g.dictionaryKey5424(b,r)\n if !memo{key=g.keyBytes(b,r)}\n\t\t\tmore := 0')
rep('p, state, _, err := g.t.find(key, more)\n\t\t\tif err != nil {','var p *bagTablePart;var state []byte\n if memo{p,state,_,err=g.t.findHashed5424(key,h,more)}else{p,state,_,err=g.t.find(key,more)}\n\t\t\tif err != nil {')
s+='''\n// Test-only direct relation-to-hash-group dictionary key and hash memo.
// Cache key and hash only, never a bagGroups state pointer across reserve/spill.
type dictionaryMemoEntry5424 struct{key []byte;hash uint64}
type dictionaryMemo5424 struct{
 m *bagMem
 dict *RelDict
 e []dictionaryMemoEntry5424
 charged int64
}
func (d *dictionaryMemo5424) spillable()int64{return d.charged}
func (d *dictionaryMemo5424) spill()error{d.m.charge(-d.charged);d.charged=0;d.e=nil;return nil}
func (d *dictionaryMemo5424) close(){d.spill();d.dict=nil;d.m.leave(d)}
func (g *bagGroup) dictionaryKey5424(b *bagBatch,r int)([]byte,uint64,bool){
 if !g.m.dictionaryMemo5424||len(g.keys)!=1||len(g.onceOf)!=0||g.keyOf[0].class!=tqClassBytes{return nil,0,false}
 a,ok:=g.in.(*sqlToBag);if !ok||a.dictionaryBatch5424==nil{return nil,0,false}
 c:=&a.dictionaryBatch5424.Cols[g.keys[0]]
 d:=g.dictionaryMemo5424
 if c.Dict==nil{if d!=nil{d.close();g.dictionaryMemo5424=nil};return nil,0,false}
 if d==nil{d=&dictionaryMemo5424{m:g.m};g.dictionaryMemo5424=d;g.m.ops=append(g.m.ops,d)}
 if d.dict!=c.Dict{
  d.spill();d.dict=c.Dict
  // Bound retained entries by the current batch economics and native budget.
  n:=len(c.Dict.B)
  if n==0||n>max(8,b.n/4){return nil,0,false}
  cost:=int64(n)*40
  if !g.m.take(cost){return nil,0,false}
  d.e=make([]dictionaryMemoEntry5424,n);d.charged=cost
 }
 if d.e==nil||!c.At(int32(r)){return nil,0,false}
 code:=int(c.Codes[r])
 if code<0||code>=len(d.e){return nil,0,false}
 e:=&d.e[code]
 if e.key!=nil{g.m.dictionaryHits5424++;return e.key,e.hash,true}
 k:=g.keyBytes(b,r);h:=g.m.hash(k,g.t.level);g.m.dictionaryMisses5424++
 if g.m.take(int64(len(k))){e.key=bytes.Clone(k);e.key=e.key[:len(e.key):len(e.key)];e.hash=h;d.charged+=int64(len(k))}
 // In case budget could not admit the key, still use the freshly computed hash.
 return k,h,true
}
'''
p.write_text(s)
