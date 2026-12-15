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
p=p.replace(old,'''    if ma4054Mode&1!=0{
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
x='ops := make([]xdOp, 0, len(fops)+8)'
assert p.count(x)==1
p=p.replace(x,'''lazy:=ma4054Mode&2!=0
    var ops []xdOp
    if !lazy {ops=make([]xdOp,0,len(fops)+8)}''')
x='''		if op.base >= 0 {
			ops = append(ops, op)
			continue
		}'''
assert p.count(x)==1
p=p.replace(x,'''		if op.base >= 0 {
            if !lazy || ops!=nil {ops = append(ops, op)}
			continue
		}''')
x='''		if lf > 0 {
			ops = append(ops, xdOp{tpos: op.tpos, n: int64(lf), base: p.base, off: p.off + p.n, res: xdResidual(lit[:lf], fwd)})'''
assert p.count(x)==1
p=p.replace(x,'''        if lazy&&ops==nil{
            if lf+lb==0{continue}
            ops=make([]xdOp,0,len(fops)+8)
            for _,prev:=range fops[:i]{
                if prev.base>=0{ops=append(ops,prev)}else if len(prev.lit)>0{
                  ops=append(ops,xdOp{tpos:prev.tpos,n:int64(len(prev.lit)),base:-1,lit:prev.lit})
                }
            }
        }
'''+x)

x='var head, lits, res []byte'
assert p.count(x)==1
p=p.replace(x,'''var head, lits, res []byte
    var resSize,litSize int
    sized:=ma4054Mode&1!=0''')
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
b.write_text(s[:i]+p+s[j:])
