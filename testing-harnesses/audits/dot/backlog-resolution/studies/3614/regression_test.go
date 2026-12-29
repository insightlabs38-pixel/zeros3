package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type bcjShort3614 struct{}
func(bcjShort3614)Write(p []byte)(int,error){return len(p)/2,nil}
func TestBCJStream3614(t *testing.T){
 var rows struct{Rows []struct{Name string;Start uint32 `json:"start_offset"`;Size int;Filtered string `json:"filtered_sha"`;Raw string `json:"raw_sha"`}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3524/out/producer.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 base:="/workspace/scratch/59970b1bf780/zs-squashfs3511/bcj3524";total:=0;arms:=0
 for _,x:=range rows.Rows{
  p,e:=os.ReadFile(filepath.Join(base,x.Name+".filtered"));if e!=nil||len(p)!=x.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=x.Filtered{t.Fatal(x.Name,e)}
  expected,e:=os.ReadFile(filepath.Join(base,x.Name+".raw"));if e!=nil{t.Fatal(e)}
  for _,chunk:=range []int{1,2,3,4,5,7,31,127,4096,65536}{
   var out bytes.Buffer;s:=newBCJStream3614(&out,x.Start);for i:=0;i<len(p);{n:=min(chunk,len(p)-i);k,e:=s.Write(p[i:i+n]);if e!=nil||k!=n||s.carry>4{t.Fatal(x.Name,chunk,k,e,s.carry)};i+=n}
   if e=s.Finish();e!=nil||!bytes.Equal(out.Bytes(),expected)||fmt.Sprintf("%x",sha256.Sum256(out.Bytes()))!=x.Raw{t.Fatal("streamed inverse",x.Name,chunk,e)}
   if e=s.Finish();e!=nil{t.Fatal("idempotent finish",e)}
   if _,e=s.Write([]byte{1});e==nil{t.Fatal("write after finish")}
   arms++;total+=len(p)
  }
  if fmt.Sprintf("%x",sha256.Sum256(p))!=x.Filtered{t.Fatal("mutated LZMA2 dictionary input")}
 }
 s:=newBCJStream3614(bcjShort3614{},0);if _,e=s.Write(bytes.Repeat([]byte{1},100));e!=io.ErrShortWrite{t.Fatal("short sink",e)}
 t.Logf("actual external BCJ raw/filtered pairs=%d chunks arms=%d exact bytes=%d; no mutation of source",len(rows.Rows),arms,total)
}
