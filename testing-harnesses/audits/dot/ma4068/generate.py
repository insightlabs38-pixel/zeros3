from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func xdEncodeFramed(')
j=s.index('// xdRecode',i)
p=s[i:j]
old='''	for _, p := range payloads {
		h = append(h, p...)
	}'''
assert p.count(old)==1
p=p.replace(old,'''    if ma4068Mode&1!=0{
      available,total:=math.MaxInt-len(h),0
      for _,p:=range payloads {
        if len(p)>available-total{return nil,nil,nil,errDelta}
        total+=len(p)
      }
      h=slices.Grow(h,total)
    }
'''+old)
s=s[:i]+p+s[j:]
i=s.index('func xdResidProgram(')
j=s.index('// xdDemoteBelow',i)
p=s[i:j]
x='var head, lits, res []byte'
assert p.count(x)==1
p=p.replace(x,'''var head, lits, res []byte
    var resSize,litSize int
    sized:=ma4068Mode&2!=0''')
x='lits = append(lits, op.lit...)'
assert p.count(x)==1
p=p.replace(x,'if sized{litSize+=len(op.lit)}else{lits=append(lits,op.lit...)}')
x='res = append(res, op.res...)'
assert p.count(x)==1
p=p.replace(x,'if sized{resSize+=len(op.res)}else{res=append(res,op.res...)}')
x='''	p := binary.AppendUvarint(nil, uint64(len(res)))
	p = append(p, res...)'''
assert p.count(x)==1
p=p.replace(x,'''    if sized{
      var rl,ll [binary.MaxVarintLen64]byte
      rn,ln:=binary.PutUvarint(rl[:],uint64(resSize)),binary.PutUvarint(ll[:],uint64(litSize))
      k:=make([]byte,0,rn+resSize+ln+litSize+len(head))
      k=append(k,rl[:rn]...)
      for _,op:=range ops{if op.base>=0&&op.res!=nil{k=append(k,op.res...)}}
      k=append(k,ll[:ln]...)
      for _,op:=range ops{if op.base<0{k=append(k,op.lit...)}}
      return append(k,head...),ops
    }
''' +x)
s=s[:i]+p+s[j:]
i=s.index('func xdRecode(')
j=s.index('// xdResidReach',i)
p=s[i:j]
old="var head, lits []byte"
new="""var head, lits []byte
    litSize:=0
    if ma4068Mode==4 && !split{
        head=make([]byte,0,len(f.prog))
    }"""
assert p.count(old)==1
p=p.replace(old,new)
old="lits = append(lits, op.lit...)"
assert p.count(old)==1
p=p.replace(old,"if ma4068Mode==4{litSize+=len(op.lit)}else{lits = append(lits, op.lit...)}")
old="p := binary.AppendUvarint(nil, uint64(len(lits)))"
assert p.count(old)==1
p=p.replace(old, """if ma4068Mode==4{
      var prefix [binary.MaxVarintLen64]byte
      n:=binary.PutUvarint(prefix[:],uint64(litSize))
      result:=make([]byte,0,n+litSize+len(head))
      result=append(result,prefix[:n]...)
      for _,op:=range f.ops{
        if op.base<0{result=append(result,op.lit...)}
      }
      return append(result,head...)
    }
""" + old)
b.write_text(s[:i]+p+s[j:])
