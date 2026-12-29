package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestDeltaStream3616(t *testing.T){
 var rows []struct{Name,Source string;Distance uint32;Size int;RawSHA string `json:"raw_sha"`;FilteredSHA string `json:"filtered_sha"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3616/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 base:="/workspace/scratch/59970b1bf780/zs-xz-delta3616";arms:=0
 for _,x:=range rows{pre,e:=os.ReadFile(filepath.Join(base,x.Name+".filtered"));if e!=nil||fmt.Sprintf("%x",sha256.Sum256(pre))!=x.FilteredSHA{t.Fatal(x.Name,e)};raw,e:=os.ReadFile(filepath.Join(base,x.Source+".raw"));if e!=nil{t.Fatal(e)}
  for _,chunk:=range []int{1,2,7,31,127,256,1024,8192,65536}{var out bytes.Buffer;w,e:=newDeltaStream3615(&out,x.Distance);if e!=nil{t.Fatal(e)}
   for i:=0;i<len(pre);{n:=min(chunk,len(pre)-i);k,e:=w.Write(pre[i:i+n]);if e!=nil||k!=n{t.Fatal(x.Name,chunk,e)};i+=n}
   if !bytes.Equal(out.Bytes(),raw)||fmt.Sprintf("%x",sha256.Sum256(out.Bytes()))!=x.RawSHA{t.Fatal(x.Name,chunk,"exact inverse")};arms++
  };if fmt.Sprintf("%x",sha256.Sum256(pre))!=x.FilteredSHA{t.Fatal("mutated filtered data")}
 }
 if _,e:=newDeltaStream3615(&bytes.Buffer{},0);e==nil{t.Fatal("invalid distance")};if _,e:=newDeltaStream3615(&bytes.Buffer{},257);e==nil{t.Fatal("invalid distance")}
 t.Logf("actual official delta+LZMA2 pairs=%d fragment arms=%d exact",len(rows),arms)
}
