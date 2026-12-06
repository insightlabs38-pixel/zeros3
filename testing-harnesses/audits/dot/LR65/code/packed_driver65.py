from pathlib import Path
import sys
d=Path(sys.argv[1])
p=d/'packed65_test.go'
s=p.read_text()
a=s.index('func (p *lr65Packed) position(')
s=s[:a]+'''func (p *lr65Packed) exec(x *authExecState, bases []authBody, q []byte, off int64)(int,error){
 if len(p.rel)>0{return lr65PackedExec(p,p.rel,x,bases,q,off)}
 return lr65PackedExec(p,p.wide,x,bases,q,off)
}

func lr65PackedExec[T interface{~uint16|~uint32}](p *lr65Packed, rel []T,x *authExecState,bases []authBody,q []byte,off int64)(int,error){
 sc:=xdOpScratch.Get().(*[]xdOp)
 defer xdOpScratch.Put(sc)
 at:=sort.Search(len(rel),func(i int)bool{return int64(rel[i])>off-p.start})-1
 wrote:=0
 end:=off+int64(len(q))-p.start
 for wrote<len(q){
  ops:=(*sc)[:0]
  for ;at<len(rel)&&int64(rel[at])<end&&len(ops)<xdMatOps;at++{
   pos,z:=int64(rel[at]),p.span
   if at+1<len(rel){z=int64(rel[at+1])}
   n:=z-pos
   o:=xdOp{tpos:p.start+pos,n:n,base:int(p.base[at]),off:int64(p.src[at])}
   if j:=p.dataAt[at];j!=xdNoData{
    v:=p.data[j:int64(j)+n:int64(j)+n]
    if o.base<0{o.lit=v}else{o.res=v}
   }
   ops=append(ops,o)
  }
  n,e:=x.exec(ops,bases,q[wrote:],off+int64(wrote))
  clear(ops);*sc=ops[:0];wrote+=n
  if e!=nil{return wrote,e}
  if n==0{return wrote,errDelta}
 }
 return wrote,nil
}

func lr65PackFrom(o *xdProg) *lr65Packed {
 if o==nil||o.span<=0||o.span>xdMaxObject{return nil}
 n:=len(o.rel)
 bytes:=17*n+int(unsafe.Sizeof(lr65Packed{}))-4*n
 if o.span<=65536{bytes-=2*n}
 if int64(bytes+cap(o.data))>=o.size(){return nil}
 for _,x:=range o.off{if x<0||x>int64(^uint32(0)){return nil}}
 p:=&lr65Packed{start:o.tpos,span:o.span,src:make([]uint32,n),dataAt:o.dat,base:o.base,data:o.data}
 if o.span<=65536{p.rel=make([]uint16,n);for i,v:=range o.rel{p.rel[i]=uint16(v)}}else{p.wide=o.rel}
 for i,x:=range o.off{p.src[i]=uint32(x)}
 return p
}
'''
p.write_text(s)
p=d/'flat65_test.go';s=p.read_text()
s=s.replace('inner *xdProg','inner *xdProg\n packed *lr65Packed',1)
s=s.replace('func (p *lr65Flat) ready() bool { return p.inner != nil }','func (p *lr65Flat) ready() bool { return p.inner != nil || p.packed != nil }',1)
s=s.replace('return p.inner.size() + int64(unsafe.Sizeof(lr65Flat{}))','n:=int64(0);if p.packed!=nil{n=p.packed.resident()}else{n=p.inner.size()};return n + int64(unsafe.Sizeof(lr65Flat{}))',1)
s=s.replace('n, e = xdExecShared(x, p.inner, bases, out, off)','if p.packed!=nil{n,e=p.packed.exec(x,bases,out,off)}else{n,e=xdExecShared(x,p.inner,bases,out,off)}',1)
p.write_text(s)
p=d/'tile65_test.go';s=p.read_text()
s=s.replace('inner       *xdProg','inner       *xdProg\n packed *lr65Packed',1)
if 'packed *lr65Packed' not in s:
 import re
 s=re.sub(r'(inner\s+\*xdProg)',r'\1\n packed *lr65Packed',s,count=1)
s=s.replace('return p.inner != nil','return p.inner != nil || p.packed != nil',1)
s=s.replace('return p.inner.size() + int64(','n:=int64(0);if p.packed!=nil{n=p.packed.resident()}else{n=p.inner.size()};return n+int64(',1)
s=s.replace('n, e := xdExecShared(x, p.inner, bases, out, off)','var n int; var e error; if p.packed!=nil{n,e=p.packed.exec(x,bases,out,off)}else{n,e=xdExecShared(x,p.inner,bases,out,off)}',1)
p.write_text(s)
p=d/'study65_test.go';s=p.read_text();a='"packed", "tiled"'
assert s.count(a)==2
s=s.replace(a,a+', "flat-packed", "tiled-packed"')
old='''			} else {
				ps[i] = lr65CompileTiles(f, ops[i])
			}
			if !ps[i].ready() {'''
assert s.count(old)==1
s=s.replace(old,'''            }else if mode==2*lr65Adaptive+2 {
                ps[i]=lr65CompileTiles(f,ops[i])
            }else{
                ps[i]=lr65CompileCombo(f,ops[i],mode==2*lr65Adaptive+4)
            }
            if !ps[i].ready() {''')
s=s.replace('mode <= 2*lr65Adaptive+2','mode <= 2*lr65Adaptive+4')
old='''					} else {
						p = lr65CompileTiles(f, op)
					}
					if !p.ready() {'''
assert s.count(old)==1
s=s.replace(old,'''                    }else if mode==2*lr65Adaptive+2{
                        p=lr65CompileTiles(f,op)
                    }else{
                        p=lr65CompileCombo(f,op,mode==2*lr65Adaptive+4)
                    }
                    if !p.ready() {''')
p.write_text(s)
