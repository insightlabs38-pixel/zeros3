package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)

// Extract the native inferred field; payload admitted only after native full proof.
func ttProject1024(z []byte, logical, field int, prefixOnly bool, out []byte)([]byte,int,int,int,bool){
 if len(z)==0||z[0]!=tbLines{return nil,0,0,0,false}
 d:=ttDecoders.Get().(*ttDecoder);defer ttDecoders.Put(d)
 *d=ttDecoder{b:z[1:],limit:2*ttHeapLimit(logical),cells:2*logical+4096,buf:d.buf[:0],small:d.small[:0],top:d.top,sub:d.sub,runs:d.runs[:0],tmpl:d.tmpl,rest:d.rest,codes:d.codes,y:d.y,col:d.col,tab:d.tab,first:d.first,cnt:d.cnt,cu:d.cu}
 n,nf:=d.uint(logical),d.uint(ttMaxFields);rows,others:=0,0
 for i:=d.uint(2*n+1);i>0&&!d.bad;i--{r:=d.uint(logical);if len(d.runs)%2==1{rows+=r}else{others+=r};d.runs=append(d.runs,r)}
 if d.bad||n==0||nf==0||rows!=n||others>logical{return nil,0,0,0,false}
 if field<0 {field=nf-1};if field>=nf{return nil,nf,n,0,false}
 for _,h:=range [2]*[]byte{&d.buf,&d.small}{if l:=d.uint(ttHeapLimit(logical));l>0{*h=slices.Grow(*h,l)[:l];if s:=d.take(d.uint(len(d.b)));d.bad||!scDecode(*h,s){return nil,nf,n,0,false}}}
 d.heapN=len(d.buf)
 for range others{d.text()};d.text();d.text()
 for len(d.top)<nf{d.top=append(d.top,ttCol{})}
 f:=d.top[:nf];for i:=range f{f[i].sep=d.text()}
 m:=nf;if prefixOnly{m=field+1}
 d.group(f[:m],n,true)
 if d.bad || !prefixOnly&&(len(d.b)!=0||d.heapAt!=d.heapN||d.smallAt!=len(d.small)){return nil,nf,n,0,false}
 // Prefix materializer retains the same dependency order; cells are emitted in row order.
 c:=&f[field];out=out[:0];var cell []byte
 for r:=range n{cell=d.cell(cell[:0],c,r);out=binary.AppendUvarint(out,uint64(len(cell)));out=append(out,cell...)}
 return out,nf,n,len(d.b),true
}
func TestBacklogTextProjection1024(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1024_ROOT")
 files:=[]string{"index744-study/filesA.tsv","ref64-structured/cldr-dates.manifest.tsv","raw/ingest84-concat.tsv","publish399/399-authority-schedule-heldout-replay/df106.tsv","fp8-557-study/panel.csv"}
 comp:=newPackCompressor();comp.static,comp.num,comp.tab=true,true,true
 selected:=0
 for _,f:=range files{
  body,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)}
  n:=min(6,(len(body)+32767)/32768);chosen:=0
  for k:=range n{
   off:=k*(len(body)-min(65536,len(body)))/max(1,n-1);b:=body[off:off+min(65536,len(body)-off)]
   z,codec:=comp.encodeAlone(b);z=bytes.Clone(z);if codec!=packCodecTable||z[0]!=tbLines{continue}
   exact:=make([]byte,len(b));st:=time.Now();if !tbDecode(exact,z)||!bytes.Equal(exact,b)||sha256.Sum256(exact)!=sha256.Sum256(b){t.Fatal("native full proof")};verify:=time.Since(st)
   _,nf,rows,_,ok:=ttProject1024(z,len(b),0,false,nil);if !ok{t.Fatal("full parse")};chosen++;selected++
   for _,field:=range []int{0,nf/4,nf/2,nf-1}{
    oracle,_,_,_,ok:=ttProject1024(z,len(b),field,false,nil);if !ok{t.Fatal("full projection")}
    var p,s []byte;var leave int
    a:=func(){var ok bool;s,_,_,_,ok=ttProject1024(z,len(b),field,false,s);if !ok{t.Fatal("stock projection")}}
    c:=func(){var ok bool;p,_,_,leave,ok=ttProject1024(z,len(b),field,true,p);if !ok{t.Fatal("prefix projection")}}
    a();c();if !bytes.Equal(oracle,p)||!bytes.Equal(oracle,s){t.Fatal("exact projected field")}
    var old,new time.Duration
    for j:=range 10{if j%2==0{st:=time.Now();a();old+=time.Since(st);st=time.Now();c();new+=time.Since(st)}else{st:=time.Now();c();new+=time.Since(st);st=time.Now();a();old+=time.Since(st)};if !bytes.Equal(oracle,p)||!bytes.Equal(oracle,s){t.Fatal("timed exact field")}}
    t.Logf("textpro1024 fixture=%s record=%d fields=%d rows=%d chosen_field=%d stored=%d out=%d unread_group_tail=%d native_verify_ns=%d full_group_ns=%d prefix_group_ns=%d",f,k,nf,rows,field,len(z),len(p),leave,verify.Nanoseconds(),old.Nanoseconds()/10,new.Nanoseconds()/10)
   }
  }
  t.Logf("textpro1024 selection fixture=%s tried=%d selected=%d",f,n,chosen)
 }
 if selected==0{t.Log("No native selected text tables in frozen exact corpus: negative selection only")}
}
