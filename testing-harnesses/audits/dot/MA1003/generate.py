from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type winShard struct {')
b=s.index('// An opt-in authority representation for byte-exact compressed artifacts.',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('ghostQ      []winKey','ghostHead int\n ghostQ []winKey')
x=r.index('func (c *winCache) want(')
y=r.index('// get returns window',x)
r=r[:x]+'''func (c *winCache) want(k winKey) bool {
 want,_,_:=c.ma1003Want(k,false)
 return want
}
func (c *winCache) ma1003Want(k winKey,allowFast bool)(want bool,data []byte,hit bool) {
 sh:=c.shard(k)
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if el,ok:=sh.ents[k];ok{
  if allowFast && ma1003Mode.Load()&2!=0{
   e:=el.Value.(*winEnt)
   if crc32.Checksum(e.data,castagnoliTable)==e.crc{
    sh.touch(el)
    c.st.hits.Add(1)
    return true,e.data,true
   }
  }
  return true,nil,false
 }
 if _,ok:=sh.flights[k];ok{return true,nil,false}
 if _,ok:=sh.ghost[k];ok{return true,nil,false}
 if len(sh.ghostQ)>=winGhost{
  if ma1003Mode.Load()&1!=0{
   i:=sh.ghostHead
   delete(sh.ghost,sh.ghostQ[i])
   sh.ghostQ[i]=k
   sh.ghostHead=(i+1)%winGhost
  }else{
   delete(sh.ghost,sh.ghostQ[0])
   sh.ghostQ=append(sh.ghostQ[1:],k)
  }
 }else{sh.ghostQ=append(sh.ghostQ,k)}
 sh.ghost[k]=struct{}{}
 c.st.bypass.Add(1)
 return false,nil,false
}

'''+r[y:]
edit('''			if !c.want(winKey{call.ID, k}) {''','''
            key:=winKey{call.ID,k}
            var want,hit bool
            var data []byte
            if ma1003Mode.Load()&4==0 || hi-lo <= (c.budget/winShards)/2{
             want,data,hit=c.ma1003Want(key,direct<0)
            }
            if !want {''')
edit('''			data, err := c.get(winKey{call.ID, k}, func() ([]byte, error) {''','''
            var err error
            if !hit{
            data,err=c.get(key,func()([]byte,error){''')
edit('''				return b.Bytes(), nil
			})
			if err != nil {''','''
             return b.Bytes(),nil
            })
            }
            if err != nil{''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
