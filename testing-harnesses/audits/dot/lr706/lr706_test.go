//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
)

type lr706Record struct {
 plain, independent, native []byte
 sum [32]byte
 indCodec byte
 off int
}
func TestLR706CodecReadPrice(t *testing.T){
 g1CDCSpecific(t,"layout")
 out:=make([]byte,0,256<<10)
 block:=make([]byte,64<<10)
 win:=make([]byte,64<<10)
 for _,file:=range []string{"nginx-1.28.3.tar.gz","curl-8.17.0.tar.gz","zstd-1.5.7.tar.gz"}{
  for _,size:=range []int{64<<10,256<<10}{
   for _,raw:=range []bool{false,true}{
    if raw&&(size!=64<<10||file!="curl-8.17.0.tar.gz"){continue}
    t.Run(fmt.Sprintf("%s/%d/raw_%t",file,size,raw),func(t *testing.T){
     path:=filepath.Join(os.Getenv("LR631_CORPUS"),file)
     bz,e:=os.ReadFile(path);mustOK(t,e)
     plain:=bz
     if !raw{
      g,e:=gzip.NewReader(bytes.NewReader(bz));mustOK(t,e)
      plain,e=io.ReadAll(g);mustOK(t,e);mustOK(t,g.Close())
     }
     n,minN:=40,12
     if len(plain)<size {t.Fatal("short source",len(plain))}
     if len(plain)<size*4 {n=minN}
     c:=newPackCompressor()
     c.blockLog=nativeBlockLog
     records:=make([]lr706Record,0,n)
     for i:=range n{
      offset:=i*(len(plain)-size)/(n-1)
      p:=plain[offset:offset+size]
      d,dc:=c.encodeIndependent(p)
      x:=lr706Record{plain:p,independent:slices.Clone(d),indCodec:dc,sum:sha256.Sum256(p),off:(i*13013)%(size-4096+1)}
      if o,ok:=c.encodeNative(p);ok{x.native=slices.Clone(o)}
      records=append(records,x)
     }
     for _,which:=range []string{"stock-size","independent","native-eligible"}{
      decode:=func(r lr706Record,part bool)(int,error){
       codec,payload:=r.indCodec,r.independent
       if len(r.native)!=0&&(which=="native-eligible"||which=="stock-size"&&len(r.native)<=len(r.independent)){codec,payload=packCodecNative,r.native}
       if part&&codec==packCodecNative{
        tbl,e:=parsePackBlocksCodec(codec,payload,len(payload),uint32(size));if e!=nil{return 0,e}
        stored:=tbl.offs[0]
        for j:=r.off>>tbl.log;j<=(r.off+4095)>>tbl.log;j++{
         n:=int(tbl.lens[j]&^packBlockRaw);start:=tbl.offs[j]
         lo,hi:=tbl.blockSpan(j,uint32(size))
         d,e:=tbl.dictBytes(nil);if e!=nil{return 0,e}
         e=tbl.decodeBlock(j,payload[start:start+n],d,block[:hi-lo],true,win[:hi-lo]);if e!=nil{return 0,e}
         a,b:=max(lo,r.off),min(hi,r.off+4096)
         if !bytes.Equal(block[a-lo:b-lo],r.plain[a:b]){t.Fatal("native exact 4KiB range")}
         stored+=n
        }
        return stored,nil
       }
       if part&&codec==packCodecRaw{
        a:=r.off
        if !bytes.Equal(payload[a:a+4096],r.plain[a:a+4096]){t.Fatal("exact raw 4KiB range")}
        return 4096,nil
       }
       data,e:=decodePackPayload(codec,payload,uint32(size),r.sum,out)
       if e==nil{
        if part{a:=r.off;if !bytes.Equal(data[a:a+4096],r.plain[a:a+4096]){t.Fatal("exact independent 4KiB range")}}else if !bytes.Equal(data,r.plain){t.Fatal("exact decoded record")}
       }
       return len(payload),e
      }
      native:=0
      for _,r:=range records{if len(r.native)!=0&&(which=="native-eligible"||which=="stock-size"&&len(r.native)<=len(r.independent)){native++}}
      for _,part:=range []bool{false,true}{
       for rep:=range 5{
        runtime.GC()
        var by int64
        t0:=df72CPU()
        for range 4{for _,r:=range records{k,e:=decode(r,part);mustOK(t,e);by+=int64(k)}}
        t.Logf("LR706 row source=%s size=%d raw=%t mode=%s span=%t rep=%d rows=%d native=%d bytes=%d cpu=%d",file,size,raw,which,part,rep,n,native,by,df72CPU()-t0)
       }
      }
     }
    })
   }
  }
 }
}
