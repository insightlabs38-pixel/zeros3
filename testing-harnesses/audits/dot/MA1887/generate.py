"""Authority verification A/B: bounded reused scratch and tested parallelism."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func (s *Store) verifyBodiesDeep(")
j=s.index("// ---- admission, migration and reversion",i)
v=s[i:j]
v=v.replace("for _, hx := range rr.AuthLive {","""bodyCheck:=func(work *[]byte,hx string) error {""")
v=v.replace("buf := make([]byte, authReadPiece)", """var buf []byte
   if ma1887Mode==0{
    buf=make([]byte,authReadPiece)
   }else{
    size:=int(min(body.Size(),authReadPiece))
    if cap(*work)<size{*work=make([]byte,size)}
    buf=(*work)[:size]
   }""")
v=v.replace('ctx.close()\n\t\tsubject := "authority " + hx[:12]', '''ctx.close()
  return err
 }
 fold:=func(hx string,err error){
  subject := "authority " + hx[:12]''')
assert "return err\n }" in v
old="\t}\n}\n\n"
assert v.endswith(old)
v=v[:-len(old)]+""" }
 if ma1887Mode < 2 {
  var work []byte
  for _,hx:=range rr.AuthLive{fold(hx,bodyCheck(&work,hx))}
  return
 }
 outcomes:=make([]error,len(rr.AuthLive))
 workers:=min(maintWorkers(),ma1887Mode)
 parallelForState(len(outcomes),workers,1,func()*[]byte{return new([]byte)},func(*[]byte){},
  func(work *[]byte,i int){outcomes[i]=bodyCheck(work,rr.AuthLive[i])})
 for i,err:=range outcomes{fold(rr.AuthLive[i],err)}
}

"""
s=s[:i]+"var ma1887Mode int\n\n"+v+s[j:]
p.write_text(s)
