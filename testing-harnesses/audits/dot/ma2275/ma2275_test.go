//go:build linux

package main

import (
 "bytes"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

func TestMA2275SparseTileExactOracle(t *testing.T){
 for _,n:=range []int{1,15,16,255,271,16383,16384,16385,65535,1048575,1048576,1048593}{
  for mode:=range 4{
   b:=b4Body(2275000+n+mode,n)
   switch mode{
   case 1: clear(b)
   case 2: clear(b[n/5:4*n/5])
   case 3:
    for i:=32;i<n;i+=4096{clear(b[i:min(i+3970,n)])}
   }
   for _,frag:=range []int{257,1<<20}{
    if n>65536&&frag==257{continue}
    input:=ma2249Fragment{bytes.NewReader(b),frag}
    old,e:=ma2249StockSketchAt(input,int64(n),16);mustOK(t,e)
    next,e:=authSketchAt(input,int64(n),16);mustOK(t,e)
    if !slices.Equal(old,next){t.Fatal("feature order or values changed",n,mode,frag)}
   }
  }
 }
}

func TestMA2275NativeSQLiteSketchExact(t *testing.T){
 root:=os.Getenv("MA2275_CORPUS")
 paths,e:=filepath.Glob(filepath.Join(root,"*.db"));mustOK(t,e)
 if len(paths)!=9{t.Fatal("missing exact SQLite holdout files",len(paths))}
 countPositive:=0
 for _,p:=range paths{
  f,e:=os.Open(p);mustOK(t,e)
  info,e:=f.Stat();mustOK(t,e)
  b,e:=os.ReadFile(p);mustOK(t,e)
  if authSketchZeroRich(b){countPositive++}
  old,e:=ma2249StockSketchAt(f,info.Size(),16);mustOK(t,e)
  next,e:=authSketchAt(f,info.Size(),16);mustOK(t,e)
  mustOK(t,f.Close())
  if !slices.Equal(old,next){t.Fatal("SQLite feature values differ",filepath.Base(p))}
 }
 if countPositive==0||countPositive==len(paths){t.Fatal("missing a populated or zero-heavy positive control",countPositive)}
 t.Logf("MA2275 exact sqlite=%d whole-buffer-gate-positive=%d",len(paths),countPositive)
}
