from pathlib import Path
import sys
dest,mode=sys.argv[1:]
typ="int" if mode in ("baseline","capint") else "uint8"
body='package main\n\nfunc lr34Count(q lr34Input, permit bool)([]byte,int,error){\n'
body+=f'rows:=make(map[[32]byte]{typ})\n'
if mode=="project":
    body+='''
if permit {
 for _,k:=range q.goal {rows[k]=0}
}
w:=authRebaseRefWork{projected:permit}
'''
else:
    body+='var w authRebaseRefWork\n'
body+='''
var s *Store
for _,r:=range q.r {
 if e:=s.authRebaseCountRefs(r,rows,&w);e!=nil{return nil,0,e}
}
out:=make([]byte,len(q.goal))
for j,k:=range q.goal {out[j]=byte(min(2,rows[k]))}
return out,len(rows),nil
}
'''
Path(dest).write_text(body)
