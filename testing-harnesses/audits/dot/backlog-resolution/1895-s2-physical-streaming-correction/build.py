import pathlib,sys
d=pathlib.Path(sys.argv[1]);orig=pathlib.Path(sys.argv[2]).read_text()
a=orig.index('func repSNencodeCPPHash(');z=orig.index('// Port source: zeros3-z3/snappyz3/snappy.go',a)
v=orig[a:z].replace('func repSNencodeCPPHash(src []byte, top uint, hf func(u, mask uint32) uint32) []byte {','func tokenCPP1895(src []byte, top uint, hf func(u, mask uint32) uint32, emit func(repSNCmd)) {').replace('\n\tdst := make([]byte, binary.MaxVarintLen32+n+n/6+64)\n\td := binary.PutUvarint(dst, uint64(n))','').replace('return dst[:d]','return').replace('d += repSNemitLiteral(dst[d:], src)','tokenLiteral1895(emit,len(src))').replace('d += repSNemitLiteral(dst[d:], src[nextEmit:ip+i])','tokenLiteral1895(emit,ip+i-nextEmit)').replace('d += repSNemitLiteral(dst[d:], src[nextEmit:ip])','tokenLiteral1895(emit,ip-nextEmit)').replace('d += repSNemitCopy(dst[d:], base-cand, l)','tokenCopy1895(emit,base-cand,l)').replace('d += repSNemitLiteral(dst[d:], src[ip:])','tokenLiteral1895(emit,len(src)-ip)')
assert v.count('tokenLiteral1895(')==4 and v.count('tokenCopy1895(')==1
p=(d/'corrections57_test.go.source').read_text();a=p.index('func lr57Aligned(');z=p.index('func TestLR57Corrections',a)
q=(d/'fastparse57_test.go.source').read_text();q=q[q.index('func lr57CommandsOnly('):]
x='package main\nimport("encoding/binary";"fmt")\n'+p[a:z]+q+v+'''
func tokenLiteral1895(emit func(repSNCmd),n int){emit(repSNCmd{Kind:repSNLiteral,Form:repSNminForm(uint32(n)),Len:uint32(n)})}
func tokenCopy1895(emit func(repSNCmd),offset,n int){
 for n>=68{emit(repSNCmd{Kind:repSNCopy2,Len:64,Off:uint32(offset)});n-=64}
 if n>64{emit(repSNCmd{Kind:repSNCopy2,Len:60,Off:uint32(offset)});n-=60}
 kind:=repSNCopy1;if n>=12||offset>=2048{kind=repSNCopy2}
 emit(repSNCmd{Kind:kind,Len:uint32(n),Off:uint32(offset)})
}
// Decoder consumes ordinary LR57 research correction runs as the exact
// predictor traverses decoded-byte frontiers; no guessed command vector.
func streamCorrection1895(p,body []byte)([]repSNCmd,error){
 bad:=fmt.Errorf("invalid correction reference");total:=uint64(len(body))
 if len(p)==0||p[0]!=4{return nil,bad};p=p[1:]
 n,k:=binary.Uvarint(p);if k<=0||n>1<<22||n>total{return nil,bad};p=p[k:]
 out:=make([]repSNCmd,0,n);var pos,guessPos,remaining uint64;var err error
 load:=func(){
  for err==nil&&remaining==0&&uint64(len(out))<n {
   h,z:=binary.Uvarint(p);if z<=0||h>>1==0||h>>1>n-uint64(len(out)){err=bad;return};p=p[z:]
   if h&1!=0{remaining=h>>1;return}
   m,w:=binary.Uvarint(p);if w<=0||m>uint64(len(p)-w){err=bad;return};p=p[w:]
   var add uint64;out,add,err=lr57AppendChecked(out,p[:m],h>>1,total-pos);if err!=nil{return};pos+=add;p=p[m:]
  }
 }
 load()
 emit:=func(c repSNCmd){at:=guessPos;guessPos+=uint64(c.Len)
  if err!=nil||remaining==0{return}
  if at<pos{return}
  if at!=pos||uint64(c.Len)>total-pos{err=bad;return}
  out=append(out,c);pos+=uint64(c.Len);remaining--;if remaining==0{load()}
 }
 for off:=0;off<len(body)&&err==nil&&remaining>0;off+=repSNMaxPredict{
  end:=min(len(body),off+repSNMaxPredict)
  tokenCPP1895(body[off:end],15,func(u,mask uint32)uint32{return repSNhashMask(u,mask,15)},emit)
 }
 if err!=nil{return nil,err};if remaining!=0||uint64(len(out))!=n||pos!=total||len(p)!=0{return nil,bad};return out,nil
}
'''
(d/'stock_oracle_test.go').write_text(x)
