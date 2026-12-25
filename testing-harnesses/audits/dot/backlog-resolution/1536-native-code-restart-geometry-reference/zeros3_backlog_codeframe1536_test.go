package main
import("bytes";"crypto/sha256";"debug/elf";"fmt";"os";"path/filepath";"runtime";"testing";"time")
type frame1536 struct{b []byte;codec byte;n int;h [32]byte}
type layout1536 struct{width int;frames []frame1536;bytes int}
func frameEncode1536(p []byte,c *packCompressor)frame1536{b,k:=c.encodeAlone(p);return frame1536{append([]byte(nil),b...),k,len(p),sha256.Sum256(p)}}
func decodeRange1536(t *testing.T,l layout1536,off,n int)[]byte{
 out:=make([]byte,0,n);end:=off+n;at:=off/l.width
 for p:=off;p<end;at++{f:=l.frames[at];raw,e:=decodePackPayload(f.codec,f.b,uint32(f.n),f.h,nil);if e!=nil{t.Fatal(e)};lo:=p-at*l.width;take:=min(end-p,len(raw)-lo);if take<=0{t.Fatal("range geometry")};out=append(out,raw[lo:lo+take]...);p+=take}
 return out
}
func TestBacklogCodeFrame1536(t *testing.T){
 root:=os.Getenv("ZS1536_GOROOT");paths:=[]string{filepath.Join(root,"bin/go"),filepath.Join(root,"bin/gofmt"),filepath.Join(root,"pkg/tool/linux_amd64/compile"),"/usr/bin/git","/usr/bin/python3","/usr/bin/ffmpeg"}
 var rawCases [][]byte
 for _,name:=range paths{f,e:=elf.Open(name);if e!=nil{continue};sec:=f.Section(".text");if sec==nil{f.Close();continue};b,e:=sec.Data();f.Close();if e!=nil{t.Fatal(e)};for _,width:=range []int{64<<10,256<<10}{if len(b)<width{continue};for i:=0;i<2;i++{at:=(len(b)-width)*(i+1)/3;rawCases=append(rawCases,append([]byte(nil),b[at:at+width]...))}}}
 c:=newPackCompressor();c.static,c.num,c.tab,c.code=true,true,true,true
 count:=0
 type sums struct{n,raw,encoded,range4,range64,alloc4,alloc64 int64}
 total:=map[[2]int]*sums{}
 for j,p:=range rawCases{
  full:=frameEncode1536(p,c);if full.codec!=packCodecCode{continue};count++
  widths:=[]int{len(p),16<<10,32<<10,64<<10};seen:=map[int]bool{}
  for _,width:=range widths{if seen[width]||width>len(p){continue};seen[width]=true
   l:=layout1536{width:width};if width==len(p){l.frames=[]frame1536{full};l.bytes=len(full.b)}else{
    l.bytes=32+16 // modeled directory-root digest and fixed framing
    for i:=0;i<len(p);i+=width{f:=frameEncode1536(p[i:min(i+width,len(p))],c);l.frames=append(l.frames,f);l.bytes+=len(f.b)+32+17}
   }
   if !bytes.Equal(decodeRange1536(t,l,0,len(p)),p){t.Fatal("whole exact")}
   key:=[2]int{len(p),width};row:=total[key];if row==nil{row=&sums{};total[key]=row}
   row.n++;row.raw+=int64(len(p));row.encoded+=int64(l.bytes)
   for _,n:=range []int{4<<10,64<<10}{if n>len(p){continue}
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
    for i:=0;i<8;i++{off:=(len(p)-n)*(i+1)/9;got:=decodeRange1536(t,l,off,n);if !bytes.Equal(got,p[off:off+n]){t.Fatal("range exact")}}
    dt:=time.Since(st);runtime.ReadMemStats(&b);if n==4<<10{row.range4+=dt.Nanoseconds()/8;row.alloc4+=int64((b.TotalAlloc-a.TotalAlloc)/8)}else{row.range64+=dt.Nanoseconds()/8;row.alloc64+=int64((b.TotalAlloc-a.TotalAlloc)/8)}
   }
   t.Logf("codeframe1536 input=%d native=%d full=%d width=%d envelopes=%d candidate=%d sha=%x",j,len(p),len(full.b),width,len(l.frames),l.bytes,full.h)
  }
 }
 if count<8{t.Fatal("insufficient actually selected code17 controls",count)}
 for k,v:=range total{t.Log(fmt.Sprintf("codeframe1536 total mode=%v cases=%d raw=%d encoded=%d range4_ns_sum=%d range64_ns_sum=%d alloc4_sum=%d alloc64_sum=%d",k,v.n,v.raw,v.encoded,v.range4,v.range64,v.alloc4,v.alloc64))}
}
