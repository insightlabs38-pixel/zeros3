package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"testing")
func TestArchBCJ3620(t *testing.T){
 var rows []struct{Arch,Name,Kind,Raw,Filtered string;Start uint32;Size int;RawSHA string `json:"raw_sha"`;FilteredSHA string `json:"filtered_sha"`}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/3620/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&rows);e!=nil{t.Fatal(e)}
 arms:=0;var total int64
 for _,x:=range rows{raw,e:=os.ReadFile(x.Raw);if e!=nil{t.Fatal(e)};pre,e:=os.ReadFile(x.Filtered);if e!=nil||fmt.Sprintf("%x",sha256.Sum256(pre))!=x.FilteredSHA{t.Fatal(x.Name,e)}
  for _,chunk:=range []int{1,2,3,4,5,7,31,127,4096,65536}{var out bytes.Buffer;w,e:=newArchBCJStream3620(&out,x.Arch,x.Start);if e!=nil{t.Fatal(e)}
   for i:=0;i<len(pre);{n:=min(chunk,len(pre)-i);k,e:=w.Write(pre[i:i+n]);if e!=nil||k!=n||w.carry>7{t.Fatal(x.Name,chunk,e,w.carry)};i+=n}
   if e=w.Finish();e!=nil||!bytes.Equal(out.Bytes(),raw)||fmt.Sprintf("%x",sha256.Sum256(out.Bytes()))!=x.RawSHA{t.Fatal(x.Name,chunk,e)};arms++;total+=int64(len(raw))
  };if fmt.Sprintf("%x",sha256.Sum256(pre))!=x.FilteredSHA{t.Fatal("mutated input")}
 }
 for _,arch:=range []string{"arm64","riscv64"}{if _,e:=newArchBCJStream3620(&bytes.Buffer{},arch,1);e==nil{t.Fatal("misaligned start")}}
 t.Logf("actual/synthetic official BCJ cases=%d fragment arms=%d decoded=%d exact",len(rows),arms,total)
}
