package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeAECRSI4442(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA string;Count,WireOffset,WireBytes int64;Width,Block,RSI int}
 type variant struct{Group int;Queries [][]json.RawMessage}
 type refrow struct{File string;SourceStudy int;Variants []variant}
 var ref struct{Rows []refrow};b,e:=os.ReadFile("/tmp/zs-resume/studies/4441/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var dirs []struct{File string;SourceStudy int;Variants []struct{Group,DirectoryBytes int;DirectorySHA string}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4442/out/directory.json");must(e);must(json.Unmarshal(b,&dirs))
 var resultN,wireBytes,samples,queries,selected int64;index:=0
 for _,a:=range []struct{study,env string}{{"4408","ZS4407_INPUT"},{"4412","ZS4412_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+a.study+"/out/result.json");must(e);var panel struct{Rows []item};must(json.Unmarshal(b,&panel))
  for _,q:=range panel.Rows{
   r:=ref.Rows[index];dref:=dirs[index];if q.File!=r.File||r.File!=dref.File{t.Fatal("reference order")}
   b,e:=os.ReadFile(filepath.Join(os.Getenv(a.env),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};z:=b[q.WireOffset:q.WireOffset+q.WireBytes];p:=AECUnsignedPredict{q.Count,q.Width,q.Block,q.RSI};wh,ch:=id(q.WireSHA),id(q.CodeSHA)
   for j,v:=range r.Variants{dr:=dref.Variants[j];if v.Group!=dr.Group{t.Fatal("group")};d,e:=BuildAECUnsignedRSIDirectory(ctx,z,p,wh,ch,v.Group,100000,q.WireBytes,q.Count*4);must(e);dh:=sha256.Sum256(d);if len(d)!=dr.DirectoryBytes||dh!=id(dr.DirectorySHA){t.Fatal("directory",q.File,j,len(d),dr.DirectoryBytes,hex.EncodeToString(dh[:]),dr.DirectorySHA)}
    for _,query:=range v.Queries{var a,n,nb int64;var digest string;must(json.Unmarshal(query[0],&a));must(json.Unmarshal(query[1],&n));must(json.Unmarshal(query[2],&nb));must(json.Unmarshal(query[3],&digest));out,used,e:=ReadAECUnsignedRSIRange(ctx,bytes.NewReader(b),q.WireOffset,p,wh,q.WireBytes,d,dh,a,n,nb,q.Count,n*4,100000);must(e);if used!=nb||aecRSISampleSHA(out)!=id(digest){t.Fatal("page range",q.File,j,a,n,used,nb)};queries++;selected+=used}
    if index==0&&j==0{
      if a,_,e:=ReadAECUnsignedRSIRange(ctx,bytes.NewReader(b),q.WireOffset,p,wh,q.WireBytes,d,dh,0,1,0,q.Count,4,100000);e==nil||a!=nil{t.Fatal("read budget")}
      if a,_,e:=ReadAECUnsignedRSIRange(ctx,bytes.NewReader(b),q.WireOffset,p,wh,q.WireBytes,d,dh,0,1,q.WireBytes,0,4,100000);e==nil||a!=nil{t.Fatal("decode budget")}
      bad:=append([]byte(nil),b...);bad[q.WireOffset]^=1;if a,_,e:=ReadAECUnsignedRSIRange(ctx,bytes.NewReader(bad),q.WireOffset,p,wh,q.WireBytes,d,dh,0,1,q.WireBytes,q.Count,4,100000);e==nil||a!=nil{t.Fatal("source page proof")}
      wrong:=append([]byte(nil),d...);wrong[len(wrong)-1]^=1;if a,_,e:=ReadAECUnsignedRSIRange(ctx,bytes.NewReader(b),q.WireOffset,p,wh,q.WireBytes,wrong,dh,0,1,q.WireBytes,q.Count,4,100000);e==nil||a!=nil{t.Fatal("directory proof")}
      if a,e:=BuildAECUnsignedRSIDirectory(ctx,z,p,wh,ch,1,1,q.WireBytes,q.Count*4);e==nil||a!=nil{t.Fatal("page count budget")}
    }
   }
   index++;resultN++;samples+=q.Count;wireBytes+=q.WireBytes
  }
 }
 if resultN!=47||samples!=351588||wireBytes!=363510||queries!=7191{t.Fatal("inventory",resultN,samples,wireBytes,queries)}
 t.Logf("exact AEC sources=%d samples=%d wire=%d queries=%d selected physical span bytes=%d",resultN,samples,wireBytes,queries,selected)
}
