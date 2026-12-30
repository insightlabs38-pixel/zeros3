package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5SZIP4445(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var external struct{Rows []struct{File,FileSHA string;Params []int;Chunks []struct{Row,Col,Mask int;Offset,WireBytes,RawBytes int64;WireSHA,RawSHA string}}}
 var ref struct{Rows []struct{File string;Chunks []struct{Row,Col int;Stored bool;Count int64;CodeSHA,WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4443/out/result.json");must(e);must(json.Unmarshal(b,&external));b,e=os.ReadFile("/tmp/zs-resume/studies/4444/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var total,coded,skipped,wireBytes,rawBytes int64
 for i,q:=range external.Rows{r:=ref.Rows[i];if q.File!=r.File{t.Fatal("file order")};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4443_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};for j,c:=range q.Chunks{rr:=r.Chunks[j];if c.Row!=rr.Row||c.Col!=rr.Col{t.Fatal("chunk identity")};z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);if sha256.Sum256(z)!=wh{t.Fatal("source chunk")};total++;wireBytes+=c.WireBytes;rawBytes+=c.RawBytes
  if c.Mask&1!=0{if !rr.Stored||sha256.Sum256(z)!=rh{t.Fatal("explicit filter skip")};skipped++;continue}
  if rr.Stored{t.Fatal("filter status")};p:=HDF5SZIPProfile{q.Params[0],q.Params[1],q.Params[2],q.Params[3],c.RawBytes};ch,ph:=id(rr.CodeSHA),id(rr.WireSHA)
  v,e:=DecodeExactHDF5SZIP(ctx,z,p,wh,rh,ch,c.WireBytes,c.RawBytes,rr.Count*4);must(e);if sha256.Sum256(v)!=rh{t.Fatal("raw value")}
  w,e:=EncodeExactHDF5SZIP(ctx,v,p,rh,ch,ph,wh,c.WireBytes,c.WireBytes,c.RawBytes,rr.Count*4);must(e);if !bytes.Equal(w,z){t.Fatal("canonical wire",q.File,c.Row,c.Col)}
  if coded==0{
   if a,e:=DecodeExactHDF5SZIP(ctx,z,p,wh,rh,ch,c.WireBytes,c.RawBytes,rr.Count*4-1);e==nil||a!=nil{t.Fatal("work budget")}
   bad:=append([]byte(nil),z...);bad[0]^=1;if a,e:=DecodeExactHDF5SZIP(ctx,bad,p,sha256.Sum256(bad),rh,ch,c.WireBytes,c.RawBytes,rr.Count*4);e==nil||a!=nil{t.Fatal("header")}
   wrong:=rh;wrong[0]^=1;if a,e:=DecodeExactHDF5SZIP(ctx,z,p,wh,wrong,ch,c.WireBytes,c.RawBytes,rr.Count*4);e==nil||a!=nil{t.Fatal("raw proof")}
   p2:=AECProfile{Count:10,Width:8,Block:10,RSI:1};if a,e:=DecodeExactAECProfile(ctx,z,p2,wh,ch,c.WireBytes,40);e==nil||a!=nil{t.Fatal("public generic strict block unchanged")}
  }
  coded++
 }}
 if len(external.Rows)!=56||total!=1204||coded!=1152||skipped!=52||wireBytes!=1837246||rawBytes!=3968830{t.Fatal("inventory",total,coded,skipped,wireBytes,rawBytes)}
 t.Logf("exact HDF5 external files=%d chunks=%d coded=%d skipped=%d wire=%d raw=%d",len(external.Rows),total,coded,skipped,wireBytes,rawBytes)
 // An original historical HDFGroup fixture is independently decoded, but
 // its noncanonical producer mode sequence must not be relabeled canonical.
 b,e=os.ReadFile("/tmp/zs-resume/studies/4446/out/result.json");must(e);must(json.Unmarshal(b,&external))
 b,e=os.ReadFile("/tmp/zs-resume/studies/4447/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 if len(external.Rows)!=1||len(external.Rows[0].Chunks)!=4{t.Fatal("historical fixture inventory")}
 q:=external.Rows[0];r:=ref.Rows[0];b,e=os.ReadFile(filepath.Join(os.Getenv("ZS4446_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("historical source")}
 for j,c:=range q.Chunks{z:=b[c.Offset:c.Offset+c.WireBytes];rr:=r.Chunks[j];wh,rh,ch,ph:=id(c.WireSHA),id(c.RawSHA),id(rr.CodeSHA),id(rr.WireSHA);p:=HDF5SZIPProfile{q.Params[0],q.Params[1],q.Params[2],q.Params[3],c.RawBytes};raw,e:=DecodeExactHDF5SZIP(ctx,z,p,wh,rh,ch,c.WireBytes,c.RawBytes,rr.Count*4);must(e);if sha256.Sum256(raw)!=rh{t.Fatal("legacy decoded raw")};if w,e:=EncodeExactHDF5SZIP(ctx,raw,p,rh,ch,ph,wh,c.WireBytes,c.WireBytes,c.RawBytes,rr.Count*4);e==nil||w!=nil{t.Fatal("legacy original not canonical")}}
 t.Log("original HDFGroup historical SZIP: four exact decoded chunks; canonical writer appropriately refuses noncanonical old producer bytes")

}
