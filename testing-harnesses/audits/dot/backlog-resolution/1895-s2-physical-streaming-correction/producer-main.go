package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"reflect";"sort";"github.com/klauspost/compress/s2";parquet "github.com/parquet-go/parquet-go";"github.com/parquet-go/parquet-go/format")
type snap struct{mode int}
func(s snap)String()string{return "SNAPPY"}
func(s snap)CompressionCodec()format.CompressionCodec{return format.Snappy}
func(s snap)Encode(dst,p []byte)([]byte,error){if s.mode==1{return s2.EncodeSnappyBetter(dst[:cap(dst)],p),nil};return s2.EncodeSnappyBest(dst[:cap(dst)],p),nil}
func(s snap)Decode(dst,p []byte)([]byte,error){return s2.Decode(dst[:cap(dst)],p)}
type row struct{Text string `parquet:"text,plain"`; Word int64 `parquet:"word,plain"`; Length int32 `parquet:"length,plain"`; Ordinal int64 `parquet:"ordinal,plain"`}
type receipt struct{Name,SHA256,SourceSHA,TensorSHA string;Version,Mode,Page,Rows,Bytes int}
func main(){source,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};tensor,e:=os.ReadFile(os.Args[2]);if e!=nil{panic(e)};out:=os.Args[3];os.MkdirAll(out,0755)
 lines:=bytes.Split(source,[]byte{10})[12000:32000];var rs []receipt
 for _,ver:=range []int{1,2}{for _,mode:=range []int{1,2}{for _,page:=range []int{16384,65536}{
  rows:=make([]row,len(lines));for i,x:=range lines{at:=(100000+i*4)%(len(tensor)-4);rows[i]=row{string(x),int64(binary.LittleEndian.Uint32(tensor[at:])),int32(len(x)),int64(i)}}
  if ver==1{sort.SliceStable(rows,func(i,j int)bool{return rows[i].Text<rows[j].Text})}
  name:=fmt.Sprintf("s2-v%d-m%d-p%d.parquet",ver,mode,page);p:=filepath.Join(out,name)
  if e=parquet.WriteFile(p,rows,parquet.Compression(snap{mode}),parquet.DataPageVersion(ver),parquet.PageBufferSize(page),parquet.MaxRowsPerRowGroup(8192));e!=nil{panic(e)}
  q,e:=parquet.ReadFile[row](p);if e!=nil||!reflect.DeepEqual(q,rows){panic(fmt.Sprintf("physical producer verify %v",e))}
  b,e:=os.ReadFile(p);if e!=nil{panic(e)}
  rs=append(rs,receipt{name,fmt.Sprintf("%x",sha256.Sum256(b)),fmt.Sprintf("%x",sha256.Sum256(source)),fmt.Sprintf("%x",sha256.Sum256(tensor)),ver,mode,page,len(rows),len(b)})
 }}}
 b,e:=json.MarshalIndent(rs,"","  ");if e!=nil{panic(e)};if e=os.WriteFile(filepath.Join(out,"manifest.json"),append(b,'\n'),0644);e!=nil{panic(e)}
}
