package main

import(
 "bytes"
 "compress/flate"
 "compress/gzip"
 "crypto/sha256"
 "debug/elf"
 "io"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type ma1570Fixture struct{name string;body []byte}

func ma1570Inputs(t *testing.T) []ma1570Fixture {
 root:=os.Getenv("MA1570_WORKSPACE")
 var out []ma1570Fixture
 for _,p:=range []struct{name,file string}{
  {"curl","lr430/inputs/curl-8.14.1.tar.gz"},{"nginx","lr430/inputs/nginx-1.28.0.tar.gz"},
 }{
  f,e:=os.Open(filepath.Join(root,p.file));mustOK(t,e)
  g,e:=gzip.NewReader(f);mustOK(t,e)
  ch:=newCDCChunker(g)
  var records [][]byte
  for {
   c,e:=ch.nextView()
   if e==io.EOF{break}
   mustOK(t,e)
   if len(c)>=16<<10{records=append(records,bytes.Clone(c))}
  }
  if len(records)<8{t.Fatal("release did not exercise CDC",p.name)}
  for i,k:=range []int{len(records)/8,len(records)/3,len(records)/2,len(records)*7/8}{
   out=append(out,ma1570Fixture{p.name+string(rune('a'+i)),records[k]})
  }
  ch.release()
  mustOK(t,g.Close());mustOK(t,f.Close())
 }
 path,e:=os.Executable();mustOK(t,e)
 elfFile,e:=elf.Open(path);mustOK(t,e)
 sec:=elfFile.Section(".text")
 if sec==nil{t.Fatal("ELF .text section not available")}
 for i:=range 2{
  b:=make([]byte,196608)
  _,e=sec.ReadAt(b,int64((i+1)*(1<<20)));mustOK(t,e)
  out=append(out,ma1570Fixture{"elf"+string(rune('a'+i)),b})
 }
 mustOK(t,elfFile.Close())
 for i,fn:=range []string{"git-2.51.3.tar.xz","ffmpeg-7.1.6.tar.xz"}{
  f,e:=os.Open(filepath.Join(root,"ma1510/corpus",fn));mustOK(t,e)
  b:=make([]byte,196608)
  _,e=f.ReadAt(b,1<<20);mustOK(t,e);mustOK(t,f.Close())
  out=append(out,ma1570Fixture{"archive"+string(rune('a'+i)),b})
 }
 return out
}

func TestMA1570NativeFrameTradeoffs(t *testing.T){
 for _,x:=range ma1570Inputs(t){
  for _,log:=range []uint8{13,14,15,16,17}{
   c:=newPackCompressor()
   c.native,c.blockLog=true,log
   st:=time.Now()
   record,codec:=c.encode(x.body)
   encodeNs:=time.Since(st).Nanoseconds()
   literals:=int64(0)
   read4K, decoded4K, read32K,decoded32K:=0,0,0,0
   var got []byte
   switch codec {
   case packCodecRaw:
    got=record
   case packCodecDeflate:
    f:=flate.NewReader(bytes.NewReader(record))
    var e error
    got,e=io.ReadAll(f);mustOK(t,e);mustOK(t,f.Close())
   case packCodecNative:
    blocks,e:=parsePackBlocksCodec(codec,record,len(record),uint32(len(x.body)))
    mustOK(t,e)
    got=make([]byte,len(x.body))
    for i:=range blocks.lens {
     a,b:=blocks.blockSpan(i,uint32(len(got)))
     n:=int(blocks.lens[i]&^packBlockRaw)
     p:=blocks.offs[i]
     mustOK(t,blocks.decodeBlock(i,record[p:p+n],packDictValue{},got[a:b],true,nil))
     if blocks.lens[i]&packBlockRaw!=0{literals+=int64(n)}
    }
    for _,w:=range []int{4096,min(32768,len(got))}{
     for j:=range 64{
      a:=(j*19381)%(len(got)-w+1)
      first,last:=a>>log,(a+w-1)>>log
      d,e:=blocks.blockSpan(first,uint32(len(got)));_ = e
      _,end:=blocks.blockSpan(last,uint32(len(got)))
      src:=0
      for i:=first;i<=last;i++ {src+=int(blocks.lens[i]&^packBlockRaw)}
      if w==4096{read4K+=src;decoded4K+=end-d}else{read32K+=src;decoded32K+=end-d}
     }
    }
   default:
    t.Fatal("unexpected selected codec",codec)
   }
   if !bytes.Equal(got,x.body){t.Fatal("chosen stored representation differs",x.name,log,codec)}
   t.Logf("MA1570 exact fixture=%s log=%d logical=%d stored=%d codec=%d raw_in_frame=%d native_4k_payload=%d native_4k_decoded=%d native_32k_payload=%d native_32k_decoded=%d encode_ns=%d sha=%x",
    x.name,log,len(x.body),len(record),codec,literals,read4K,decoded4K,read32K,decoded32K,encodeNs,sha256.Sum256(x.body))
  }
 }
}
