package main

import("io";"sync/atomic";"testing";"bytes";"crypto/sha256";"reflect")
var ma1068Limit,ma1068Builds,ma1068Sizing,ma1068Writes,ma1068Reused,ma1068Staged atomic.Int64
type ma1068Key struct {sha [32]byte;size int64;wp dwDcoreWParams;price bool}
type ma1068Tape struct {key ma1068Key; cap,limit int64; cur []byte;parts [][]byte;overflow bool}

func (t *ma1068Tape) seal(){
 if len(t.cur)!=0 {t.parts=append(t.parts,t.cur);t.cur=nil}
}
func (t *ma1068Tape) align(n int64) {
 if fill:=int64(len(t.cur));fill>0&&(n<0||fill+n>xdPieceSize||fill>=authAlignFill){t.seal()}
}
func(t *ma1068Tape) Write(p []byte)(int,error){
 n:=len(p)
 if t.overflow{return n,nil}
 for len(p)>0 {
  if t.cur==nil {
   // Reserve a full native piece, not a slice length hidden by extra cap.
   if xdPieceSize>t.limit-t.cap {t.cur=nil;t.parts=nil;t.overflow=true;return n,nil}
   t.cur=make([]byte,0,xdPieceSize);t.cap+=xdPieceSize
  }
  k:=min(xdPieceSize-len(t.cur),len(p))
  t.cur=append(t.cur,p[:k]...);p=p[k:]
  if len(t.cur)==xdPieceSize {t.seal()}
 }
 return n,nil
}
type ma1068Tee struct {dst io.Writer;t *ma1068Tape}
func(x *ma1068Tee) align(n int64){
 if y,ok:=x.dst.(dwDcore_aligner);ok{y.align(n)}
 x.t.align(n)
}
func(x *ma1068Tee) Write(p []byte)(int,error){
 n,e:=x.dst.Write(p)
 if e!=nil{return n,e}
 x.t.Write(p[:n])
 return n,nil
}
func TestMA1068Tape(t *testing.T){
 w:=&authPieceWriter{buf:make([]byte,0,xdPieceSize)}
 tape:=&ma1068Tape{limit:2<<20}
 tee:=&ma1068Tee{w,tape}
 for i:=range 173{
  b:=bytes.Repeat([]byte{byte(i)},700+i*19)
  k:=int64(len(b));if i%9==0{k=-1}
  tee.align(k);if _,e:=tee.Write(b);e!=nil{t.Fatal(e)}
 }
 tape.seal()
 if tape.overflow{t.Fatal("unexpected overflow")}
 a,e:=w.finish();if e!=nil{t.Fatal(e)}
 var c []authPiece
 for _,k:=range tape.parts{c=append(c,authPiece{sha256.Sum256(k),int64(len(k))})}
 if !reflect.DeepEqual(a,c){t.Fatal("physical piece identity/boundaries changed")}
 d:=&ma1068Tape{limit:2*xdPieceSize}
 d.Write(make([]byte,2*xdPieceSize+1))
 if !d.overflow||d.cap>d.limit||d.parts!=nil{t.Fatal("retained too much")}
}
