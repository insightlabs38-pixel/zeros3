def transform(s):
 a=s.index('func BuildF2FSSelectedDirectory');z=s.index('// ReadF2FSSelectedRange',a);t=s[a:z]
 old='if need>int64(cap)+2036{return fail("indirect node unqualified")}'
 new='if need>int64(cap)+2036+1018*1018{return fail("indirect node geometry or budget")}'
 assert t.count(old)==1;t=t.replace(old,new)
 old='if int64(len(ptr))!=need{return fail("direct node coverage")}'
 new='''if int64(len(ptr))<need{raw,receipt,e:=node(u(z[4060:]),ino,3);if e!=nil{return nil,e};v.Nodes=append(v.Nodes,receipt);for j:=0;j<1018&&int64(len(ptr))<need;j++{if e:=ctx.Err();e!=nil{return nil,e};dn,dr,e:=node(u(raw[j*4:]),ino,uint32(4+j));if e!=nil{return nil,e};v.Nodes=append(v.Nodes,dr);k:=min(int64(1018),need-int64(len(ptr)));for i:=int64(0);i<k;i++{ptr=append(ptr,u(dn[i*4:]))}}}
   if int64(len(ptr))!=need{return fail("single indirect node coverage")}'''
 assert t.count(old)==1;t=t.replace(old,new)
 return s[:a]+t+s[z:]
