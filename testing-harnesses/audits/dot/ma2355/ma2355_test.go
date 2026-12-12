//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "math/rand/v2"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

func TestMA2355OverlapEquivalence(t *testing.T) {
 rng:=rand.New(rand.NewPCG(2355,42))
 const prefix=320
 for dist:=1;dist<=273;dist++{
  for n:=dist+1;n<=273;n++{
   var a,b,c [prefix+273+16]byte
   for i:=range a{a[i]=byte(rng.Uint32())}
   b,c=a,a
   for i:=0;i<n;i++{a[prefix+i]=a[prefix-dist+i]}
   ma2355Overlap(b[prefix:prefix+n],b[prefix-dist:prefix])
   ma2355OverlapWord(c[prefix:prefix+n],c[prefix-dist:prefix])
   if a!=b||a!=c{t.Fatal(dist,n)}
  }
 }
}

func TestMA2355DecodeOverlap(t *testing.T){
 type block struct{ data,code []byte }
 dec:=[]func([]byte,int,[]byte,*lzrcModel)error{lzrcDecode,ma2355Doubling16,lzrcDecode,ma2355Doubling32,ma2355Word16}
 fixtures:=map[string][]byte{}
 for _,name:=range []string{"nginx-1.28.3.tar.gz","zstd-1.5.7.tar.gz"}{
  f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),name));mustOK(t,e)
  h,e:=gzip.NewReader(f);mustOK(t,e)
  data,e:=io.ReadAll(io.LimitReader(h,12<<20));mustOK(t,e)
  mustOK(t,h.Close());mustOK(t,f.Close())
  fixtures[name]=data
 }
 fixtures["repeat-control"]=bytes.Repeat([]byte("aaaaa:12345678:abcdefgh:abcdefgh:abcd\n"),16384)
 for _,name:=range []string{"nginx-1.28.3.tar.gz","zstd-1.5.7.tar.gz","repeat-control"}{
  data:=fixtures[name]
  t.Run(name,func(t *testing.T){
   const width=64<<10
   var blocks []block
   for i:=range 24{
    p:=i*(len(data)-width)/23
    d:=data[p:p+width]
    enc:=newLZRCEncoder(); c,ok:=enc.encodeBlock(nil,d,width+width/8+64)
    if !ok{t.Fatal("cannot encode",name,i)}
    blocks=append(blocks,block{d,c})
   }
   buf:=make([]byte,width)
   ma2355Count=[8]uint64{}
   for _,b:=range blocks{
    var m lzrcModel;m.reset()
    mustOK(t,ma2355Census(buf,0,b.code,&m))
    if !bytes.Equal(buf,b.data){t.Fatal("census altered bytes")}
    for _,f:=range dec{
     var mt lzrcModel;mt.reset()
     mustOK(t,f(buf,0,b.code,&mt))
     if mt!=m||!bytes.Equal(buf,b.data){t.Fatal("decoder state/bytes changed")}
    }
   }
   t.Logf("MA2355 census fixture=%s output=%d all=%d allbytes=%d min16=%d bytes16=%d min32=%d bytes32=%d dist1=%d bytes1=%d",name,width*len(blocks),ma2355Count[0],ma2355Count[1],ma2355Count[2],ma2355Count[3],ma2355Count[4],ma2355Count[5],ma2355Count[6],ma2355Count[7])
   for rep:=range 7{
    for arm:=range len(dec){
     m:=(arm+rep)%len(dec);f:=dec[m]
     var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     cpu:=df72CPU()
     const rounds=12
     var st lzrcModel
     for range rounds{for _,b:=range blocks{
      st.reset();if e:=f(buf,0,b.code,&st);e!=nil{t.Fatal(fmt.Errorf("timed stream: %w",e))}
     }}
     cpu=df72CPU()-cpu;runtime.ReadMemStats(&after)
     t.Logf("MA2355 row fixture=%s rep=%d mode=%d rounds=%d cpu=%d alloc=%d allocs=%d",name,rep,m,rounds,cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
    }
   }
  })
 }
}
