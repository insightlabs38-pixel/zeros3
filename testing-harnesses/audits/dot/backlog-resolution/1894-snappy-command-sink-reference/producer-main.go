package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"github.com/klauspost/compress/s2")
type row struct{Name,Source,Raw,Encoded,RawSHA,EncodedSHA string;Offset,N,Mode int}
func main(){
 out:=os.Args[1];os.MkdirAll(out,0755);var rows []row
 for i,path:=range os.Args[2:]{b,e:=os.ReadFile(path);if e!=nil{panic(e)}
  for _,n:=range []int{4096,16384,65536}{off:=((i+3)*197531)%(len(b)-n);p:=b[off:off+n];name:=fmt.Sprintf("%d-%d",i,n)
   raw:=name+".raw";if e=os.WriteFile(filepath.Join(out,raw),p,0644);e!=nil{panic(e)}
   for mode,fn:=range []func([]byte,[]byte)[]byte{s2.EncodeSnappy,s2.EncodeSnappyBetter,s2.EncodeSnappyBest}{
    packed:=fn(nil,p);q,e:=s2.Decode(nil,packed);if e!=nil||!bytes.Equal(q,p){panic("external exact decode")}
    file:=fmt.Sprintf("%s-%d.snappy",name,mode);if e=os.WriteFile(filepath.Join(out,file),packed,0644);e!=nil{panic(e)}
    rows=append(rows,row{name,filepath.Base(path),raw,file,fmt.Sprintf("%x",sha256.Sum256(p)),fmt.Sprintf("%x",sha256.Sum256(packed)),off,n,mode})
   }
  }
 }
 b,e:=json.MarshalIndent(rows,"","  ");if e!=nil{panic(e)};if e=os.WriteFile(filepath.Join(out,"manifest.json"),append(b,'\n'),0644);e!=nil{panic(e)}
}
