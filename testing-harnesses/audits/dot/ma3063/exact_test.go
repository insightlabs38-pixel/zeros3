package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestMA3063ExactStockFrames(t *testing.T){
 n:=0
 for _,p:=range []string{"curl-8.24.0.tar.gz","cmake-4.3.6.tar.gz"}{
  for _,plain:=range []bool{false,true}{
   f,e:=os.Open(filepath.Join(os.Getenv("MA3058_ARCHIVES"),p));if e!=nil{t.Fatal(e)}
   var r io.Reader=f
   var g *gzip.Reader
   if plain{g,e=gzip.NewReader(f);if e!=nil{t.Fatal(e)};r=g}
   b,e:=io.ReadAll(io.LimitReader(r,512<<10));if g!=nil{g.Close()};f.Close()
   if e!=nil||len(b)!=512<<10{t.Fatalf("fixture %s %d %v",p,len(b),e)}
   sum:=sha256.Sum256(b)
   ops:=[]xdOp{{base:-1,n:int64(len(b)),lit:b}}
   for _,limit:=range []int64{0,64<<10,128<<10}{
    a,ar,ac,e:=ma3063StockFramed(nil,ops,b,sum,128<<10,limit,xdEncOpts{});if e!=nil{t.Fatal(e)}
    out,or,oc,e:=xdEncodeFramed(nil,ops,b,sum,128<<10,limit,xdEncOpts{})
    if e!=nil||!bytes.Equal(a,out)||!reflect.DeepEqual(ar,or)||!reflect.DeepEqual(ac,oc){t.Fatalf("changed envelope %s %t %d %v",p,plain,limit,e)}
    h,more,e:=xdParseHeader(out)
    if e!=nil||more||(limit==0&&len(h.frames)!=1)||(limit!=0&&len(h.frames)<4){t.Fatalf("geometry %d %v",len(h.frames),e)}
    written:=0
    for i,f:=range h.frames {
     ops,e:=xdDecodeFrame(&h,i,out[f.poff:f.poff+f.plen]);if e!=nil{t.Fatal(e)}
     for _,op:=range ops{
      end:=written+len(op.lit)
      if op.base!=-1||!bytes.Equal(op.lit,b[written:end]){t.Fatalf("changed raw bytes at %d",written)}
      written=end
     }
    }
    if written!=len(b){t.Fatalf("restored %d expected %d",written,len(b))}
    n++
   }
  }
 }
 t.Logf("MA3063 exact stock frames and reconstruction=%d",n)
}
