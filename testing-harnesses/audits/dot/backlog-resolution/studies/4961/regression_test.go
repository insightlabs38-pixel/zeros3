package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
type udifAlternateHeader4961 struct{raw []byte;off,n int64;v byte;seen int}
func(r *udifAlternateHeader4961)ReadAt(p []byte,off int64)(int,error){n,e:=bytes.NewReader(r.raw).ReadAt(p,off);if off==r.off&&int64(len(p))==r.n&&n>=2{p[1]=r.v;r.seen++};return n,e}
func TestUDIFReceipt4961(t *testing.T){
 var q struct{Rows []struct{File,SourceSHA,VirtualSHA string;VirtualBytes int64}};p,e:=os.ReadFile("/tmp/zs-resume/studies/4589/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&q);e!=nil{t.Fatal(e)}
 x:=q.Rows[0];raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4583_INPUT"),x.File));if e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();d,e:=BuildUDIFDirectory(ctx,bytes.NewReader(raw),int64(len(raw)),id(x.SourceSHA),id(x.VirtualSHA),int64(len(raw)),8<<20,1<<20,1<<20,2<<20,100,1000,10000,32);if e!=nil{t.Fatal(e)}
 full,e:=ReadUDIFRange(ctx,bytes.NewReader(raw),d,0,d.VirtualBytes,d.VirtualBytes,int64(len(raw)),d.VirtualBytes);if e!=nil||sha256.Sum256(full)!=id(x.VirtualSHA){t.Fatal("original proof",e)}
 forged:=&UDIFDirectory{SourceSHA:d.SourceSHA,VirtualSHA:d.VirtualSHA,SourceBytes:d.SourceBytes,VirtualBytes:d.VirtualBytes,Runs:append([]UDIFRun(nil),d.Runs...),HasCRCMismatch:d.HasCRCMismatch,ExternalVirtualProof:d.ExternalVirtualProof}
 if _,e=ReadUDIFRange(ctx,bytes.NewReader(raw),forged,0,1,1,int64(len(raw)),d.VirtualBytes);e==nil{t.Fatal("unbound diagnostic receipt admitted")}
 if _,e=OpenUDIFReaderAt(ctx,bytes.NewReader(raw),forged,1,int64(len(raw)),d.VirtualBytes,0);e==nil{t.Fatal("unbound view admitted")}
 var chosen UDIFRun;for _,r:=range d.Runs{if r.Stored>0{chosen=r;break}};if chosen.Stored==0{t.Fatal("actual nonempty run")}
 var coded UDIFRun;for _,r:=range d.Runs{if r.Type==0x80000005&&r.Stored>2&&r.Stored!=32768{coded=r;break}};if coded.Stored==0{t.Fatal("actual zlib run")}
 cmf,flg:=raw[coded.Offset],raw[coded.Offset+1]
 changedHeader:=(flg&0x20)|((flg&0xc0)^0x40)
 changedHeader+=byte((31-int((uint16(cmf)<<8|uint16(changedHeader))%31))%31)
 if changedHeader==flg{t.Fatal("alternate header equal")}
 first:=bytes.Clone(raw[coded.Offset:coded.Offset+coded.Stored]);second:=bytes.Clone(first);second[1]=changedHeader
 aa,e:=udifDecode(first,coded.Type,coded.Bytes);if e!=nil{t.Fatal(e)};bb,e:=udifDecode(second,coded.Type,coded.Bytes);if e!=nil||!bytes.Equal(aa,bb){t.Fatal("alternate valid wire changes logical data",e)}
 alternate:=&udifAlternateHeader4961{raw:raw,off:coded.Offset,n:coded.Stored,v:changedHeader}
 if forged,e:=BuildUDIFDirectory(ctx,alternate,int64(len(raw)),id(x.SourceSHA),id(x.VirtualSHA),int64(len(raw)),8<<20,1<<20,1<<20,2<<20,100,1000,10000,32);e==nil||forged!=nil||alternate.seen==0{t.Fatal("separately observed semantically identical stored wire admitted",e,alternate.seen)}

 // Exported diagnostic copies cannot redirect authenticated selections.
 d.SourceSHA=[32]byte{};d.VirtualSHA=[32]byte{};d.VirtualBytes=1;d.SourceBytes=1;d.ExternalVirtualProof=false
 for i:=range d.Runs{d.Runs[i]=UDIFRun{Type:0,Bytes:1}};for i:=range d.Parts{d.Parts[i].Runs=nil}
 n:=min(int64(4096),chosen.Bytes);off:=chosen.Logical
 got,e:=ReadUDIFRange(ctx,bytes.NewReader(raw),d,off,n,n,int64(len(raw)),int64(len(full)));if e!=nil||!bytes.Equal(got,full[off:off+n]){t.Fatal("diagnostic mutation affected proof",e)}
 v,e:=OpenUDIFReaderAt(ctx,bytes.NewReader(raw),d,n,int64(len(raw)),int64(len(full)),0);if e!=nil{t.Fatal(e)};out:=make([]byte,n);k,e:=v.ReadAt(out,off);if e!=nil||k!=len(out)||!bytes.Equal(out,got){t.Fatal("immutable view",e)}
 // Selected stored source is checked independently, even after directory proof.
 changed:=bytes.Clone(raw);changed[chosen.Offset]^=1
 if z,e:=ReadUDIFRange(ctx,bytes.NewReader(changed),d,off,n,n,int64(len(changed)),int64(len(full)));e==nil||z!=nil{t.Fatal("changed source direct read")}
 v,e=OpenUDIFReaderAt(ctx,bytes.NewReader(changed),d,n,int64(len(changed)),int64(len(full)),0);if e!=nil{t.Fatal(e)}
 out=bytes.Repeat([]byte{0x5a},int(n));k,e=v.ReadAt(out,off);if k!=0||e==nil||!bytes.Equal(out,bytes.Repeat([]byte{0x5a},int(n))){t.Fatal("changed selected source result",k,e)}
 t.Logf("actual public diagnostic mutations and forged receipt refused/isolated; selected stored source corruption returns no bytes, retained proof runs=%d",len(d.readReceipt.runs))
}
func TestUDIFSourceSpan4961(t *testing.T){
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");if e!=nil{t.Fatal(e)};raw=raw[:(1<<20)+19]
 ctx:=context.Background();whole:=sha256.Sum256(raw);var spans []udifSourceSpan
 for _,q:=range [][2]int64{{0,3},{32766,32770},{32770,65540},{65540,65541},{90001,200003},{int64(len(raw))-4,int64(len(raw))}}{
  spans=append(spans,udifSourceSpan{q[0],q[1],sha256.Sum256(raw[q[0]:q[1]])})
 }
 // Source order may differ from logical descriptor order.
 for i,j:=0,len(spans)-1;i<j;i,j=i+1,j-1{spans[i],spans[j]=spans[j],spans[i]}
 if e=udifBindSource(ctx,bytes.NewReader(raw),int64(len(raw)),whole,append([]udifSourceSpan(nil),spans...));e!=nil{t.Fatal("sequential source/span proof",e)}
 wrong:=append([]udifSourceSpan(nil),spans...);wrong[2].sha[0]^=1
 if e=udifBindSource(ctx,bytes.NewReader(raw),int64(len(raw)),whole,wrong);e==nil{t.Fatal("incorrect stored span proof admitted")}
 wrong=append([]udifSourceSpan(nil),spans...);wrong=append(wrong,udifSourceSpan{32767,32769,sha256.Sum256(raw[32767:32769])})
 if e=udifBindSource(ctx,bytes.NewReader(raw),int64(len(raw)),whole,wrong);e==nil{t.Fatal("overlap admitted")}
 bogus:=whole;bogus[0]^=1;if e=udifBindSource(ctx,bytes.NewReader(raw),int64(len(raw)),bogus,spans);e==nil{t.Fatal("incorrect source admitted")}
}
