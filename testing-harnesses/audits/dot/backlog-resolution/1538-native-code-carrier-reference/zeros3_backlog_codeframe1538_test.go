package main
import("bytes";"crypto/sha256";"debug/elf";"os";"path/filepath";"runtime";"testing";"time")
type payload1538 struct{b []byte;k byte;n int;h [32]byte}
func encode1538(c *packCompressor,p []byte)payload1538{b,k:=c.encodeAlone(p);return payload1538{append([]byte(nil),b...),k,len(p),sha256.Sum256(p)}}
func read1538(t *testing.T,p payload1538,off,n int)[]byte{
 if p.k==packCodecNative||p.k==packCodecBlocked{
  b,e:=parsePackBlocksCodec(p.k,p.b,len(p.b),uint32(p.n));if e!=nil||b.dict!=([32]byte{}){t.Fatal("actual standalone block table",e)}
  out:=make([]byte,0,n);end:=off+n
  for i:=off>>b.log;i<=(end-1)>>b.log;i++{lo,hi:=b.blockSpan(i,uint32(p.n));raw:=make([]byte,hi-lo);at:=b.offs[i];stored:=int(b.lens[i]&^packBlockRaw);if e=b.decodeBlock(i,p.b[at:at+stored],packDictValue{},raw,true,nil);e!=nil{t.Fatal("verified block",e)};out=append(out,raw[max(off,lo)-lo:min(end,hi)-lo]...)}
  return out
 }
 raw,e:=decodePackPayload(p.k,p.b,uint32(p.n),p.h,nil);if e!=nil{t.Fatal(e)};return append([]byte(nil),raw[off:off+n]...)
}
func TestBacklogCodeCarrier1538(t *testing.T){
 root:=os.Getenv("ZS1538_GOROOT");paths:=[]string{filepath.Join(root,"bin/go"),filepath.Join(root,"bin/gofmt"),filepath.Join(root,"pkg/tool/linux_amd64/compile"),"/usr/bin/git","/usr/bin/python3","/usr/bin/ffmpeg"}
 c:=newPackCompressor();c.static,c.tab,c.num,c.code=true,true,true,true
 typed:=newPackCompressor();typed.static,typed.tab,typed.num,typed.code=true,true,true,false
 b16:=newBlockCompressor(true,14);b16.static,b16.tab,b16.num,b16.code=false,false,false,false
 b64:=newBlockCompressor(true,16);b64.static,b64.tab,b64.num,b64.code=false,false,false,false
 count:=0
 type sums struct{cases,bytes,ns4,ns64,nswhole,alloc4 int64}
 results:=map[string]*sums{}
 for _,path:=range paths{f,e:=elf.Open(path);if e!=nil{continue};sec:=f.Section(".text");if sec==nil{f.Close();continue};buf,e:=sec.Data();f.Close();if e!=nil{t.Fatal(e)};const width=256<<10;if len(buf)<width{continue}
  for j:=0;j<2;j++{at:=(len(buf)-width)*(j+1)/3;raw:=append([]byte(nil),buf[at:at+width]...);code:=encode1538(c,raw);if code.k!=packCodecCode{continue};count++
   ps:=map[string]payload1538{"code17":code,"typed":encode1538(typed,raw),"blocked16":encode1538(b16,raw),"blocked64":encode1538(b64,raw)}
   for name,p:=range ps{all,e:=decodePackPayload(p.k,p.b,uint32(len(raw)),p.h,nil);if e!=nil||!bytes.Equal(all,raw){t.Fatal("exact whole",name,e)}
    r:=results[name];if r==nil{r=&sums{};results[name]=r};r.cases++;r.bytes+=int64(len(p.b));t.Logf("codecarrier1538 input=%s:%d arm=%s codec=%d bytes=%d",filepath.Base(path),j,name,p.k,len(p.b))
    for _,n:=range []int{4<<10,64<<10,width}{runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();for i:=0;i<8;i++{off:=(width-n)*(i+1)/9;got:=read1538(t,p,off,n);if !bytes.Equal(got,raw[off:off+n]){t.Fatal("exact selected",name,n)}};dt:=time.Since(st);runtime.ReadMemStats(&b);switch n{case 4<<10:r.ns4+=dt.Nanoseconds()/8;r.alloc4+=int64((b.TotalAlloc-a.TotalAlloc)/8);case 64<<10:r.ns64+=dt.Nanoseconds()/8;default:r.nswhole+=dt.Nanoseconds()/8}}
   }
   // Reference only: 64KiB independent native carriers, plus explicit directory proof bytes.
   fs:=[]payload1538{};sz:=48;for i:=0;i<width;i+=64<<10{p:=encode1538(c,raw[i:i+(64<<10)]);fs=append(fs,p);sz+=len(p.b)+49}
   r:=results["framed64"];if r==nil{r=&sums{};results["framed64"]=r};r.cases++;r.bytes+=int64(sz)
   for _,n:=range []int{4<<10,64<<10,width}{runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();for i:=0;i<8;i++{off:=(width-n)*(i+1)/9;end:=off+n;var got []byte;for k:=off/(64<<10);k<=(end-1)/(64<<10);k++{lo:=max(off,k*(64<<10))-k*(64<<10);hi:=min(end,(k+1)*(64<<10))-k*(64<<10);got=append(got,read1538(t,fs[k],lo,hi-lo)...)};if !bytes.Equal(got,raw[off:end]){t.Fatal("exact framed range")}};dt:=time.Since(st);runtime.ReadMemStats(&b);switch n{case 4<<10:r.ns4+=dt.Nanoseconds()/8;r.alloc4+=int64((b.TotalAlloc-a.TotalAlloc)/8);case 64<<10:r.ns64+=dt.Nanoseconds()/8;default:r.nswhole+=dt.Nanoseconds()/8}}
  }
 }
 if count<8{t.Fatal("selected actual code records",count)}
 for name,r:=range results{t.Logf("codecarrier1538 total arm=%s cases=%d bytes=%d ns4sum=%d ns64sum=%d nswholesum=%d alloc4sum=%d",name,r.cases,r.bytes,r.ns4,r.ns64,r.nswhole,r.alloc4)}
}
