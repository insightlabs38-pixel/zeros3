package main
import("bytes";"compress/flate";"crypto/sha256";"fmt";"os";"path/filepath";"runtime")
func main(){if len(os.Args)!=3{panic("inputs")};raw,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};if fmt.Sprintf("%x",sha256.Sum256(raw))!="a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80"{panic("identity")}
fmt.Println(runtime.Version());for _,level:=range []int{1,6,9,flate.HuffmanOnly}{for _,i:=range []int{0,2,8}{var out bytes.Buffer;f,e:=flate.NewWriter(&out,level);if e!=nil{panic(e)};p:=raw[i*65536:(i+1)*65536];if _,e=f.Write(p);e!=nil{panic(e)};if e=f.Close();e!=nil{panic(e)};n:=fmt.Sprintf("go-%d-%d.deflate",level,i);if e=os.WriteFile(filepath.Join(os.Args[2],n),out.Bytes(),0600);e!=nil{panic(e)};fmt.Printf("%s %d %x\n",n,out.Len(),sha256.Sum256(out.Bytes()))}}}
