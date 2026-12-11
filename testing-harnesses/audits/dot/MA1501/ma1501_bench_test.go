package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func BenchmarkMA1501WarmNativeIndexCache(b *testing.B) {
  dir:=b.TempDir()
  objs:=map[string][]byte{"a":genRandomBytes(43871,3<<20)}
  s,e:=OpenStore(dir);mustOKTB(b,e);mustOKTB(b,s.CreateBucket("b"))
  _,e=s.PutObject("b","a",objs["a"],"application/octet-stream",nil);mustOKTB(b,e)
  s.sealSegments();mustOKTB(b,s.Close());s,e=OpenStore(dir);mustOKTB(b,e)
  var wire []byte
  for _,pk:=range s.packSnap().packs{
    f,e:=os.Open(pk.path);mustOKTB(b,e)
    x,e:=buildRemoteReadIndex(f,pk.size,pk.id,0);mustOKTB(b,e);mustOKTB(b,f.Close())
    if len(x)>len(wire){wire=x}
  }
  mustOKTB(b,s.Close())
  v,e:=parseRemoteReadIndex(wire);mustOKTB(b,e)
  row:=v.entries[len(v.entries)/2]
  fdir:=b.TempDir();seed:=filepath.Join(fdir,"source")
  full:=make([]byte,packHeaderSize+len(wire));copy(full[packHeaderSize:],wire);mustOKTB(b,os.WriteFile(seed,full,0600))
  dig:=sha256.Sum256(wire)
  body:=&remoteBody{side:remoteSidecar{ReadIndexBytes:int64(len(wire)),ReadIndexSHA256:hex.EncodeToString(dig[:])}}
  max:=int(remoteReadIndexCacheBytes)/len(wire)-16
  if max<1024||max>8192{b.Fatal("unexpected test cache scale",max)}
  paths:=make([]string,max)
  for i:=range paths{paths[i]=filepath.Join(fdir,fmt.Sprintf("stub-%05d",i));mustOKTB(b,os.Link(seed,paths[i]))}
  defer resetMA1501()
  for _,n:=range []int{32,1024,max}{
   for _,shape:=range []string{"burst","uniform"}{
    for _,clients:=range []int{1,4}{
     b.Run(fmt.Sprintf("n%d/%s/client%d",n,shape,clients),func(b *testing.B){
       resetMA1501()
       pointers:=make([]*remoteReadIndex,n)
       for i:=range n{
          x:=body.readIndex(paths[i]);if x==nil{b.Fatal("missing warm index")}
          got,ok:=x.find(row.off);if !ok||!bytes.Equal(got.data,row.data){b.Fatal("wrong verified warm row")}
          pointers[i]=x
       }
       var next atomic.Uint64
       var bad atomic.Bool
       b.SetParallelism(clients);b.ReportAllocs();b.ResetTimer()
       b.RunParallel(func(p *testing.PB){
          i:=int(next.Add(1))*19
          for p.Next(){
            k:=i*137%n
            if shape=="burst"{k=(i/20)*133%n}
            if body.readIndex(paths[k])!=pointers[k]{bad.Store(true)}
            i++
          }
       })
       b.StopTimer();if bad.Load(){b.Fatal("validated warm index disappeared")}
     })
    }
   }
  }
}
