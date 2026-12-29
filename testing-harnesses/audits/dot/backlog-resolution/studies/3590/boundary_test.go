package main
import("bufio";"bytes";"context";"testing")
func TestListingUTF8AcrossScratch3590(t *testing.T){
 for _,prefix:=range []int{4093,4094,4095,4096,4097}{
  p:=append(bytes.Repeat([]byte{'x'},prefix),[]byte("😀\u2028\u2029")...);v:=&NARView{r:bytes.NewReader(p),size:int64(len(p))};s:=narSpan{0,int64(len(p))}
  if e:=v.narListingString(context.Background(),nil,s);e!=nil{t.Fatal(prefix,e)}
  var out bytes.Buffer;b:=bufio.NewWriter(&out);if e:=v.narListingString(context.Background(),b,s);e!=nil{t.Fatal(e)};if e:=b.Flush();e!=nil{t.Fatal(e)}
  if !bytes.Equal(out.Bytes(),append(append([]byte{'"'},p...),'"')){t.Fatal("literal Unicode",prefix)}
  p[len(p)-1]=0xff;v.r=bytes.NewReader(p);if e:=v.narListingString(context.Background(),nil,s);e==nil{t.Fatal("invalid UTF8 accepted")}
 }
}
