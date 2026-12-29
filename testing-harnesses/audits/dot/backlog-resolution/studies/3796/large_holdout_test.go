package main
import("bytes";"context";"crypto/sha256";"os";"testing")
func TestBacklogNativeSparsePeriodFallback3796(t *testing.T){
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");if e!=nil{t.Fatal(e)}
 for _,x:=range []struct{name string;size int;repeat bool}{{"small-real-source",1<<20,false},{"large-repeated-nonuniform",(64<<20)+4096,true}}{
  t.Run(x.name,func(t *testing.T){
   var p []byte
   if x.repeat{p=bytes.Repeat(raw[:65536],1025)[:x.size]}else{p=bytes.Clone(raw[:x.size])}
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   root,e:=s.VolumeImport(bytes.NewReader(p),int64(len(p)),VolumeGeometry{Block:65536});if e!=nil{t.Fatal(e)}
   r,e:=s.VolumeOpenReader(root.Volume,root.Gen);if e!=nil{t.Fatal(e)};defer r.Close()
   for _,crc:=range []bool{false,true}{
    var stock,new bytes.Buffer
    a,e:=r.writeAndroidSparseStock3796(context.Background(),&stock,4096,crc,0);if e!=nil{t.Fatal(e)}
    b,e:=r.writeAndroidSparse(context.Background(),&new,4096,crc,0);if e!=nil{t.Fatal(e)}
    if !bytes.Equal(stock.Bytes(),new.Bytes())||a.CRC32!=b.CRC32||a.LogicalBytes!=b.LogicalBytes||a.Chunks!=b.Chunks||a.RawBytes!=b.RawBytes||a.ZeroBytes!=b.ZeroBytes||a.FillBytes!=b.FillBytes{t.Fatal("stock wire and receipt parity",a,b)}
    parsed,e:=OpenAndroidSparse(bytes.NewReader(new.Bytes()),int64(new.Len()),0,int64(new.Len()));if e!=nil{t.Fatal(e)}
    for _,at:=range []int64{0,int64(len(p)/2),int64(len(p)-4096)}{q:=make([]byte,4096);n,e:=parsed.ReadAt(q,at);if e!=nil||n!=4096||sha256.Sum256(q)!=sha256.Sum256(p[at:at+4096]){t.Fatal("actual selected fallback",at,e)}}
    t.Logf("%s crc=%t stock/new source reads=%d/%d exact wire=%d",x.name,crc,a.SourceReadBytes,b.SourceReadBytes,new.Len())
   }
  })
 }
}
