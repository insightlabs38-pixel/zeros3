package main
import("os";"encoding/json";"crypto/sha256";"fmt")
type chunk struct{Offset,Bytes int;SHA string}
func main(){r:=map[string][]chunk{};for _,p:=range os.Args[1:]{b,e:=os.ReadFile(p);if e!=nil{panic(e)};if string(b[:4])=="PAR1"{panic("format-specific page cuts need full detector")};for i:=0;i<len(b);{n:=findCDCBoundary(b[i:]);if n<=0{panic("zero cut")};h:=sha256.Sum256(b[i:i+n]);r[p]=append(r[p],chunk{i,n,fmt.Sprintf("%x",h)});i+=n}};if e:=json.NewEncoder(os.Stdout).Encode(r);e!=nil{panic(e)}}
