from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func TestLR64NativeFrames(')
s=s[:i]+'''func lr64Copy(start,finish,shift int64,raw,base []byte) xdOp {
 o:=xdOp{base:0,tpos:start,n:finish-start,off:start+shift}
 v,w:=raw[start:finish],base[o.off:o.off+o.n]
 if !bytes.Equal(v,w){o.res=xdResidual(v,w)}
 return o
}

func lr64Join(ops []xdOp,raw,base []byte,gap int64)[]xdOp{
 var out []xdOp
 for i:=0;i<len(ops);{
  o:=ops[i]
  if o.base<0{out=append(out,o);i++;continue}
  d:=o.off-o.tpos;end,j:=o.tpos+o.n,i+1
  for k:=j;k<len(ops)&&ops[k].tpos-end<=gap;k++ {
   v:=ops[k]
   if v.base==0&&v.off-v.tpos==d {end,j=v.tpos+v.n,k+1}
  }
  if j==i+1{out=append(out,o)}else{out=append(out,lr64Copy(o.tpos,end,d,raw,base))}
  i=j
 }
 return out
}
func lr64Diagonal(raw,base []byte,start,end int,d int64)[]xdOp{
 a,z:=int64(start),int64(end)
 l,h:=max(a,-d),min(z,int64(len(base))-d)
 add:=func(a,b int64)xdOp{return xdOp{base:-1,tpos:a,n:b-a,lit:raw[a:b]}}
 if l>=h{return []xdOp{add(a,z)}}
 var o []xdOp
 if a<l{o=append(o,add(a,l))}
 o=append(o,lr64Copy(l,h,d,raw,base))
 if h<z{o=append(o,add(h,z))}
 return o
}
func lr64Shifts(ops []xdOp)[]int64{
 m:=map[int64]int64{}
 for _,o:=range ops{if o.base==0{m[o.off-o.tpos]+=o.n}}
 var keys []int64
 for k:=range m{keys=append(keys,k)}
 sort.Slice(keys,func(i,j int)bool{if m[keys[i]]!=m[keys[j]]{return m[keys[i]]>m[keys[j]]};return keys[i]<keys[j]})
 return keys[:min(2,len(keys))]
}

func lr64Probe(t *testing.T,f lr64Frame,base []byte,start int64)(int,int){
 if !f.copied{return 0,0}
 entry:=xdFrame{tpos:start,span:f.span,mode:f.mode,plen:int64(len(f.program))}
 hh:=xdHeader{ver:xdVersionResid,frames:[]xdFrame{entry},bases:[]xdBaseRef{{Size:int64(len(base))}}}
 ops,e:=xdDecodeFrame(&hh,0,f.program);if e!=nil{t.Fatal("frame price probe",e)}
 cached:=xdCompile(entry,ops);if cached==nil{t.Fatal("frame price compile")}
 n:=min(4096,int(f.span));buf:=make([]byte,n)
 r:=&lr64Basis{Reader:bytes.NewReader(base)}
 var state authExecState
 var mw,mr int
 for i:=range 9{
  off:=start+(f.span-int64(n))*int64(i)/8
  r.reads,r.n=0,0
  k,e:=xdExecShared(&state,cached,[]authBody{r},buf,off)
  if e!=nil||k!=n{t.Fatal("frame price reads",k,e)}
  mw,mr=max(mw,r.n),max(mr,r.reads)
 }
 return mw,mr
}

'''+s[i:]
old='for _, p := range cases {'
assert s.count(old)==1
s=s.replace(old,'''if os.Getenv("LR64_FRESH")=="1" {
 cases=append(cases,[2]string{"System.Text.Json-10.0.3","System.Text.Json-10.0.4"},[2]string{"System.Text.Json-9.0.4","System.Text.Json-10.0.4"},
 [2]string{"Microsoft.Extensions.DependencyInjection-10.0.3","Microsoft.Extensions.DependencyInjection-10.0.4"},
 [2]string{"Microsoft.Extensions.DependencyInjection-9.0.4","Microsoft.Extensions.DependencyInjection-10.0.4"})
 }
 for _, p := range cases {''')
old='for _, span := range []int{16 << 10, 64 << 10, 256 << 10} {'
assert s.count(old)==1
s=s.replace(old,'''for _, span := range []int{16 << 10, 64 << 10, 256 << 10} {
 if os.Getenv("LR64_64_ONLY")=="1"&&span!=64<<10{continue}''')
s=s.replace('var rf, nf, hf, lf []lr64Frame','var rf, nf, hf, lf, df, mf, sf, gf []lr64Frame')
s=s.replace('var rtime, ntime, literalTime int64','var rtime, ntime, literalTime, extraTime int64')
needle='f := lr64FrameOf(lr64Ops(t, raw, x, x, b, off, end, false), b, x[off:end], int64(off))'
assert s.count(needle)==1
s=s.replace(needle,'''ro:=lr64Ops(t,raw,x,x,b,off,end,false)
 f:=lr64FrameOf(ro,b,x[off:end],int64(off))''')
needle='n := lr64FrameOf(lr64Ops(t, norm, mx, x, b, off, end, true), b, x[off:end], int64(off))'
assert s.count(needle)==1
s=s.replace(needle,'''no:=lr64Ops(t,norm,mx,x,b,off,end,true)
 n:=lr64FrameOf(no,b,x[off:end],int64(off))''')
needle='rf, nf, lf = append(rf, f), append(nf, n), append(lf, l)'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
 ts=time.Now()
 m:=lr64FrameOf(lr64Join(no,x,b,32),b,x[off:end],int64(off))
 diag:=lr64FrameOf(lr64Diagonal(x,b,off,end,0),b,x[off:end],int64(off))
 shifts:=append(lr64Shifts(ro),lr64Shifts(no)...)
 for _,s:=range shifts{if s!=0{alt:=lr64FrameOf(lr64Diagonal(x,b,off,end,s),b,x[off:end],int64(off));if len(alt.program)<len(diag.program){diag=alt}}}
 rich,guard:=f,f
 rb,rc:=lr64Probe(t,f,b,int64(off))
 for _,alt:=range []lr64Frame{n,m,diag,l}{
  if len(alt.program)<len(rich.program){rich=alt}
  if len(alt.program)>=len(guard.program){continue}
  ab,ac:=lr64Probe(t,alt,b,int64(off))
  if ab<=rb+1024&&ac<=rc+1{guard=alt}
 }
 df,mf,sf,gf=append(df,diag),append(mf,m),append(sf,rich),append(gf,guard)
 extraTime+=time.Since(ts).Microseconds()
''')
old='{"literal", lf, literalTime}, {"raw", rf, rtime}, {"mask", nf, ntime}, {"hybrid", hf, rtime + ntime}'
assert s.count(old)==1
s=s.replace(old,old+', {"diagonal",df,rtime+ntime+extraTime},{"coalesce",mf,ntime+extraTime},{"rich",sf,rtime+ntime+extraTime},{"guard",gf,rtime+ntime+extraTime}')
Path(sys.argv[2]).write_text(s)
