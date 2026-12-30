package main
import("bytes";"compress/flate";"encoding/binary";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"reflect";"testing";"time")
func TestBacklogNativeExactKeyPage4204(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var mf []struct{File,ContentSHA string;Offset,Size int64;Keys,Postings int}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json");must(e);must(json.Unmarshal(p,&mf));raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"),"pages.bin"));must(e)
 l:=ExactKeyPageLimits{Keys:32768,Postings:32768,KeyBytes:1<<20,PayloadBytes:4<<20,WireBytes:4<<20,TotalKeyBytes:16<<20}
 counts:=[4]int{};total,plain,frontWire,autoWire,frontCompressed:=0,0,0,0,0;start:=time.Now()
 for _,m:=range mf{
  b:=raw[m.Offset:m.Offset+m.Size];h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=m.ContentSHA{t.Fatal("actual fixture")};c:=exactKeyCursor{p:b};var a []ExactKeyPageEntry
  for i:=0;i<m.Keys;i++{n,e:=c.count(l.KeyBytes);must(e);key,e:=c.take(n);must(e);n,e=c.count(l.Postings);must(e);ords:=make([]uint64,n);for j:=range ords{ords[j],e=c.u();must(e)};a=append(a,ExactKeyPageEntry{bytes.Clone(key),ords})}
  if c.at!=len(b){t.Fatal("fixture extent")}
  w,d,e:=EncodeExactKeyPage(ctx,a,l);must(e);if d!=h{t.Fatal("independent canonical hash")}
  got,e:=DecodeExactKeyPage(ctx,w,h,l);must(e);if !reflect.DeepEqual(a,got){t.Fatal("exact key page",m.File)}
  counts[w[4]]++;total+=m.Keys;autoWire+=len(w);plain+=len(b)
  fp,e:=exactKeyFront(ctx,a,l);must(e);frontWire+=len(fp);var z bytes.Buffer;zw,e:=flate.NewWriter(&z,3);must(e);_,e=zw.Write(fp);must(e);must(zw.Close())
  hdr:=[]byte("NIP1");hdr=append(hdr,0);hdr=binary.AppendUvarint(hdr,uint64(m.Keys));hdr=binary.AppendUvarint(hdr,uint64(m.Postings));hdr=binary.AppendUvarint(hdr,uint64(len(fp)));hdr=append(hdr,h[:]...);frontCompressed+=len(hdr)+min(len(fp),z.Len())
  if m.File=="controlled duplicate postings and digit widths"{
   // Explicitly exercise both raw template and front paths by forcing mode
   // payload construction, plus strict malformed/truncated identity checks.
   q,e:=exactKeyTemplate(ctx,a,l);must(e);v,e:=exactKeyReadTemplate(ctx,q,m.Keys,m.Postings,l);must(e);if !reflect.DeepEqual(a,v){t.Fatal("template controls")}
   for i:=0;i<len(w);i++{if x,e:=DecodeExactKeyPage(ctx,w[:i],h,l);e==nil||x!=nil{t.Fatal("truncation",i)}}
   if x,e:=DecodeExactKeyPage(ctx,append(append([]byte{},w...),0),h,l);e==nil||x!=nil{t.Fatal("tail")}
   small:=l;small.TotalKeyBytes=1;if x,e:=DecodeExactKeyPage(ctx,w,h,small);e==nil||x!=nil{t.Fatal("aggregate key cap")};if _,_,e:=EncodeExactKeyPage(ctx,a,small);e==nil{t.Fatal("encode aggregate key cap")}
   var wrong [32]byte;copy(wrong[:],[]byte{1});if x,e:=DecodeExactKeyPage(ctx,w,wrong,l);e==nil||x!=nil{t.Fatal("wrong digest")}
   bad:=append([]ExactKeyPageEntry(nil),a...);bad[1].Ordinals=[]uint64{3,3};if _,_,e:=EncodeExactKeyPage(ctx,bad,l);e==nil{t.Fatal("duplicate ordinal")}
  }
 }
 if total!=327128{t.Fatal("actual+controlled inventory",total)}
 t.Logf("actual and controlled pages=%d keys=%d canonicalBytes=%d rawFrontBytes=%d frontOnlyWireBytes=%d selectedWireBytes=%d modes=%v elapsedNS=%d",len(mf),total,plain,frontWire,frontCompressed,autoWire,counts,time.Since(start).Nanoseconds())
}
