package main
import("bytes";"compress/flate";"encoding/binary";"fmt";"os";"io")
func main(){d,e:=os.ReadFile("/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz");if e!=nil{panic(e)};var b bytes.Buffer;w,e:=flate.NewWriter(&b,flate.NoCompression);if e!=nil{panic(e)};w.Write(d);w.Close();v:=b.Bytes();fmt.Printf("raw %d orig %d first %x\n",len(v),len(d),v[:20]);for i:=0;i<len(v);{if i+5>len(v){fmt.Printf("tail %d %x\n",i,v[i:]);break};n:=int(binary.LittleEndian.Uint16(v[i+1:i+3]));comp:=binary.LittleEndian.Uint16(v[i+3:i+5]);fmt.Printf("offset %d header %02x n %d complement %04x\n",i,v[i],n,comp);if v[i]&6!=0||uint16(n)!=^comp{break};i+=5+n}
r:=flate.NewReader(bytes.NewReader(v));x,e:=io.ReadAll(r);fmt.Println("exact",bytes.Equal(d,x),e)
}
