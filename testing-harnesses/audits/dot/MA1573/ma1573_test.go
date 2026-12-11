package main

import (
 "bytes"
 "compress/flate"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type ma1573Batch struct{
 rows []compactCandidate
 bytes map[[32]byte][]byte
}
func ma1573CDC(t *testing.T,path string)ma1573Batch{
 t.Helper()
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 chunker:=newCDCChunker(g)
 defer chunker.release()
 d:=ma1573Batch{bytes:make(map[[32]byte][]byte)}
 for len(d.rows)<32{
  v,e:=chunker.nextView();if e==io.EOF{break};mustOK(t,e)
  if len(v)<16<<10{continue}
  digest:=sha256.Sum256(v)
  if d.bytes[digest]!=nil{continue}
  d.bytes[digest]=bytes.Clone(v)
  d.rows=append(d.rows,compactCandidate{sum:digest,size:int64(len(v))})
 }
 if len(d.rows)<16{t.Fatal("too few genuine CDC rows",path,len(d.rows))}
 return d
}

func TestMA1573WidthAwareColdPricing(t *testing.T){
 root:=os.Getenv("MA1573_WORKSPACE")
 for _,x:=range []struct{name,path string}{
  {"curl","lr430/inputs/curl-8.14.1.tar.gz"},{"nginx","lr430/inputs/nginx-1.28.0.tar.gz"},
  {"jq","lr442/inputs/jq-1.8.1.tar.gz"},{"libpng","lr442/inputs/libpng-1.6.51.tar.gz"},
 }{
  t.Run(x.name,func(t *testing.T){
   batch:=ma1573CDC(t,filepath.Join(root,x.path))
   var logical int64
   for _,r:=range batch.rows{logical+=r.size}
   lookup:=func(d [32]byte)([]byte,error){return batch.bytes[d],nil}
   st:=time.Now()
   old:=selectNativeDict(batch.rows,lookup,nativeDictMaxBytes)
   setup:=time.Since(st)
   for _,width:=range []uint8{16,14,17}{
    start:=time.Now()
    tuned:=ma1573PickAtWidth(batch.rows,lookup,nativeDictMaxBytes,nil,0,width)
    newSetup:=time.Since(start)
    if width==nativeBlockLog{
     if (old==nil)!=(tuned==nil)||old!=nil&&(old.sha!=tuned.sha||!bytes.Equal(old.stream,tuned.stream)) {
      t.Fatal("default width must keep dictionary identity")
     }
    }
    for arm,d:=range []*packDict{old,tuned,nil}{
     comp:=newPackCompressor()
     comp.native,comp.blockLog,comp.blk=true,width,d
     var dictBytes,stored,native,deflate int64
     var dict packDictValue
     if d!=nil{
      dictBytes=int64(2*len(d.stream))
      dict=packDictValue{data:d.data,model:d.model}
     }
     st:=time.Now()
     for _,r:=range batch.rows{
      v:=batch.bytes[r.sum]
      encoded,codec:=comp.encode(v)
      stored+=int64(len(encoded))
      var got []byte
      switch codec{
      case packCodecRaw:got=encoded
      case packCodecDeflate:
       deflate++
       q:=flate.NewReader(bytes.NewReader(encoded))
       var err error
       got,err=io.ReadAll(q);mustOK(t,err);mustOK(t,q.Close())
      case packCodecNative:
       native++
       blocks,e:=parsePackBlocksCodec(codec,encoded,len(encoded),uint32(len(v)));mustOK(t,e)
       got=make([]byte,len(v))
       for i,l:=range blocks.lens {
        a,z:=blocks.blockSpan(i,uint32(len(v)))
        o:=blocks.offs[i]
        mustOK(t,blocks.decodeBlock(i,encoded[o:o+int(l&^packBlockRaw)],dict,got[a:z],true,nil))
       }
      default:t.Fatal("unexpected codec",codec)
      }
      if !bytes.Equal(got,v){t.Fatal("valid priced record changed",x.name,width,arm)}
     }
     wall:=time.Since(st)
     t.Logf("MA1573 exact fixture=%s width=%d arm=%d logical=%d rows=%d native=%d deflate=%d dict_bytes=%d payload=%d total=%d old_setup_ns=%d new_setup_ns=%d paired_encode_decode_ns=%d",
      x.name,width,arm,logical,len(batch.rows),native,deflate,dictBytes,stored,stored+dictBytes,setup.Nanoseconds(),newSetup.Nanoseconds(),wall.Nanoseconds())
    }
   }
  })
 }
}
