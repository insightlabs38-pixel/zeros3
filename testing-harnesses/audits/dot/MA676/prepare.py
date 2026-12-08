from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='payload, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)), rgPlanCacheEntry+1))'
assert s.count(a)==1
s=s.replace(a,'payload, err = readPlanPayload676(payload)')
i=s.index('// get returns an entry\'s payload, or nil.')
s=s[:i]+'''var poolRead676 bool // experiment switch
type planInflator676 struct{
  src bytes.Reader
  rd io.ReadCloser
}
var planInflators676=sync.Pool{New:func()any{
    p:=&planInflator676{}
    p.rd=flate.NewReader(&p.src)
    return p
}}
func readPlanPayload676(payload []byte)([]byte,error){
  if !poolRead676 {
    return io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)),rgPlanCacheEntry+1))
  }
  p:=planInflators676.Get().(*planInflator676)
  p.src.Reset(payload)
  if err:=p.rd.(flate.Resetter).Reset(&p.src,nil);err!=nil {
    p.src.Reset(nil)
    return nil,err
  }
  data,err:=io.ReadAll(io.LimitReader(p.rd,rgPlanCacheEntry+1))
  _=p.rd.Close()
  p.src.Reset(nil)
  planInflators676.Put(p)
  return data,err
}

'''+s[i:]
Path(argv[2]).write_text(s)
