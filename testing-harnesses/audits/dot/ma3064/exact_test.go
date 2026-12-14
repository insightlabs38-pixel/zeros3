package main
import (
 "bytes"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)
func TestMA3064ExactGramChoices(t *testing.T){
 from,e:=os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-3.8.8.tar.gz"));if e!=nil{t.Fatal(e)}
 repeat:=bytes.Repeat([]byte("source/alpha/short/stdout."),2300)
 corpus:=[]struct{sources [][]byte;lit []byte}{{[][]byte{repeat},repeat[12:8345]},{[][]byte{from[:91254]},from[173:35184]},
 {[][]byte{from[:101213],repeat},append(bytes.Clone(repeat[18:9117]),from[3411:20425]...)},
 {[][]byte{repeat},nil},{[][]byte{from[:16800]},[]byte("abcde")}}
 n:=0
 for _,x:=range corpus{
  f:=xdEncFrame{span:int64(len(x.lit)),prog:x.lit,lits:[][2]int{{0,len(x.lit)}}}
  old:=ma3064StockBuild([]xdEncFrame{f},x.sources)
  next:=xdBuildDictIndex([]xdEncFrame{f},x.sources)
  o:=old.need(&f);k:=next.need(&f)
  if !reflect.DeepEqual(o,k){t.Fatalf("needed grams differ %d != %d",len(o),len(k))}
  for key,pos:=range old.pos{
   if !reflect.DeepEqual(pos,next.pos[key]){t.Fatalf("changed positions for %x",key)}
  }
  for key,pos:=range next.pos{
   if !reflect.DeepEqual(pos,old.pos[key]){t.Fatalf("unexpected position for %x",key)}
  }
  n++
 }
 t.Logf("MA3064 exact gram profiles=%d",n)
}
