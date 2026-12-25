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

type pro1022Shape struct { row,start,n int; widths []byte; data []byte }
func pro1022Parse(b []byte, logical int)(s pro1022Shape,ok bool){
 if len(b)==0 || b[0]!=tbRows{return s,false}; b=b[1:]
 var u [3]uint64
 for i:=range u { v,k:=binary.Uvarint(b);if k<=0{return s,false};u[i]=v;b=b[k:] }
 if u[0]<2 || u[0]>uint64(logical) || u[1]>=u[0] || u[2]==0 || u[2]>u[0] || u[2]>uint64(len(b)){return s,false}
 s.row,s.start=int(u[0]),int(u[1]);s.n=(logical-s.start)/s.row
 if s.n<1{return s,false}
 s.widths=b[:u[2]];b=b[u[2]:]
 sum:=0
 for _,c:=range s.widths{if c>3{return s,false};sum+=1<<c}
 if sum!=s.row{return s,false}
 edge:=logical-s.n*s.row
 if len(b)<edge{return s,false};s.data=b[edge:];return s,true
}
func pro1022Width(s pro1022Shape, sel []bool)int{w:=0;for i,c:=range s.widths{if sel[i]{w+=1<<c}};return w}
// Reference only. Input is owned immutable bytes verified by complete native decode + SHA before this call.
func pro1022Project(dst, scratch []byte,s pro1022Shape,sel []bool)([]byte,int,bool){
 wsel:=pro1022Width(s,sel); if len(dst)!=s.n*wsel{return scratch,0,false}
 b:=s.data;at,read:=0,0
 for i,c:=range s.widths{
  w:=1<<c; l,k:=binary.Uvarint(b);if k<=0{return scratch,read,false};b=b[k:]
  size:=l;if size==0{size=uint64(s.n*w)};if size>uint64(len(b)){return scratch,read,false}
  payload:=b[:size];b=b[size:]
  if !sel[i]{continue}
  read+=int(size);col:=payload
  if l!=0{scratch=slices.Grow(scratch[:0],s.n*w)[:s.n*w];if !nxDecode(scratch,payload){return scratch,read,false};col=scratch}
  for r:=range s.n{copy(dst[r*wsel+at:r*wsel+at+w],col[r*w:r*w+w])}
  at+=w
 }
 return scratch,read,len(b)==0
}
func pro1022Extract(dst,body []byte,s pro1022Shape,sel []bool){
 wsel:=pro1022Width(s,sel);at,in:=0,0
 for i,c:=range s.widths{w:=1<<c;if sel[i]{for r:=range s.n{from:=s.start+r*s.row+in;copy(dst[r*wsel+at:r*wsel+at+w],body[from:from+w])};at+=w};in+=w}
}
func TestBacklogTableProjection1022(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1022_ROOT");if root==""{t.Fatal("fixture root absent")}
 comp:=newPackCompressor();comp.static,comp.num,comp.tab=true,true,true
 names:=[]string{"pdal-liblas-test-real-dev-28.bin","pdal-autzen-real-dev-34.bin","pdal-liblas-test-real-hold-28.bin","pdal-autzen-real-hold-34.bin","pdal-color-control-34.bin"}
 selected:=0
 for _,name:=range names{
  b,err:=os.ReadFile(filepath.Join(root,"rows122","fixtures",name));if err!=nil{t.Fatal(err)}
  trials:=12;if len(b)<65536{trials=1};nsel:=0
  for q:=0;q<trials;q++{
   off:=q*(len(b)-min(len(b),65536))/max(1,trials-1);body:=b[off:off+min(len(b)-off,65536)]
   z,codec:=comp.encodeAlone(body);z=bytes.Clone(z)
   if codec!=packCodecTable || z[0]!=tbRows{continue};nsel++;selected++
   full:=make([]byte,len(body));sum:=sha256.Sum256(body);st:=time.Now()
   if !tbDecode(full,z)||sha256.Sum256(full)!=sum||!bytes.Equal(full,body){t.Fatal("native complete proof failed")};verify:=time.Since(st)
   s,ok:=pro1022Parse(z,len(body));if !ok{t.Fatal("native shape")}
   for _,mode:=range []string{"first","middle","last","quarter","all"}{
    sel:=make([]bool,len(s.widths))
    for i:=range sel{switch mode{case "first":sel[i]=i==0;case "middle":sel[i]=i==len(sel)/2;case "last":sel[i]=i==len(sel)-1;case "quarter":sel[i]=i%4==0;case "all":sel[i]=true}}
    out,oracle:=make([]byte,s.n*pro1022Width(s,sel)),make([]byte,s.n*pro1022Width(s,sel));pro1022Extract(oracle,body,s,sel)
    var scratch []byte;var read int
    scratch,read,ok=pro1022Project(out,scratch,s,sel);if !ok||!bytes.Equal(out,oracle){t.Fatal("projected bytes differ")}
    const loops=10
    var stock,proj time.Duration
    a:=func(){if !tbDecode(full,z){t.Fatal("native decode")};pro1022Extract(out,full,s,sel)}
    p:=func(){scratch,_,ok=pro1022Project(out,scratch,s,sel);if !ok{t.Fatal("projection")}}
    for j:=0;j<loops;j++{if j%2==0{st:=time.Now();a();stock+=time.Since(st);st=time.Now();p();proj+=time.Since(st)}else{st:=time.Now();p();proj+=time.Since(st);st=time.Now();a();stock+=time.Since(st)};if !bytes.Equal(out,oracle){t.Fatal("timed exact output mismatch")}}
    t.Logf("pro1022 fixture=%s rec=%d mode=%s body=%d stored=%d row=%d start=%d fields=%d projected=%d selected_encoded=%d column_encoded=%d verify_ns=%d stock_ns=%d project_ns=%d",name,q,mode,len(body),len(z),s.row,s.start,len(s.widths),len(out),read,len(s.data),verify.Nanoseconds(),stock.Nanoseconds()/loops,proj.Nanoseconds()/loops)
   }
  }
  t.Logf("pro1022 selection fixture=%s selected=%d tried=%d",name,nsel,trials)
 }
 if selected==0{t.Fatal("no native binary table records elected")}
}
