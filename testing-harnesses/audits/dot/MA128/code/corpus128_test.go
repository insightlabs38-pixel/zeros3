package main
import("bytes";"crypto/sha256";"fmt";"os";"path/filepath";"strings";"testing")
func TestMA128Corpus(t *testing.T){
 paths:=os.Getenv("MA128_INPUTS");if paths==""{t.Skip("set MA128_INPUTS")}
 for _,src:=range strings.Split(paths,":"){
  raw,e:=os.ReadFile(src);if e!=nil{t.Fatal(e)}
  want:=make([][]byte,0,160)
  seen:=map[[32]byte]bool{}
  c:=newPackCompressor()
  f,e:=os.CreateTemp(t.TempDir(),"corpus128-*.pack");if e!=nil{t.Fatal(e)}
  b:=&packBuilder{f:f,path:f.Name(),w:newPackWriter(f),off:packHeaderSize}
  var h [packHeaderSize]byte;putPackHeader(h[:]);b.w.Write(h[:])
  for i:=range 160{
   n:=[]int{64,768,4096,9000,64<<10}[i%5]
   off:=(i*37139+i*i*11)%(len(raw)-n+1)
   v:=raw[off:off+n];sum:=sha256.Sum256(v)
   if seen[sum]{continue};seen[sum]=true
   enc,codec:=c.encodeIndependent(v)
   b.addEncoded(sum,len(v),enc,codec);want=append(want,v)
  }
  name,_,e:=b.Finish();if e!=nil{t.Fatal(e)}
  i:=0
  info,_,e:=verifyPackFileWhile(name,func(_ packEntry,out,_ []byte)bool{
   if i>=len(want)||!bytes.Equal(out,want[i]){t.Fatalf("corpus exactness %d",i)}
   i++;return true
  })
  if e!=nil||i!=len(want){t.Fatalf("corpus count %d/%d %v",i,len(want),e)}
  fmt.Printf("CORPUS128\t%s\t%d\t%d\t%s\n",filepath.Base(src),i,info.size,info.id)
 }
}
