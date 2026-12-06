package main

import(
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "errors"
 "fmt"
 "io"
 "os"
 "testing"
)

func write128(t testing.TB,n,width int,kind string)(string,[][]byte){
 t.Helper()
 f,e:=os.CreateTemp(t.TempDir(),"scrub128-*.pack")
 if e!=nil{t.Fatal(e)}
 b:=&packBuilder{f:f,path:f.Name(),w:newPackWriter(f),off:packHeaderSize}
 var hdr [packHeaderSize]byte
 putPackHeader(hdr[:]);b.w.Write(hdr[:])
 c:=newPackCompressor()
 c.blockLog=15
 want:=make([][]byte,0,n)
 for i:=range n{
  raw:=make([]byte,width)
  for j:=range raw{raw[j]=byte((j%143+i)%17)}
  binary.LittleEndian.PutUint64(raw,uint64(i))
  var data=raw;kindCode:=packCodecRaw
  switch kind{
  case "deflate":data,kindCode=c.encodeIndependent(raw)
  case "blocked":if x,ok:=c.encodeBlocked(raw);ok{data,kindCode=x,packCodecBlocked}
  case "native":if x,ok:=c.encodeNative(raw);ok{data,kindCode=x,packCodecNative}
  }
  h:=sha256.Sum256(raw)
  b.addEncoded(h,len(raw),data,kindCode);want=append(want,raw)
 }
 file,_,e:=b.Finish()
 if e!=nil{t.Fatal(e)}
 return file,want
}

var cases128=[]struct{label,kind string;n,w int}{
 {"tiny-64","deflate",24,64},{"small-768","deflate",192,768},{"medium-4k","deflate",512,4096},{"raw-large","raw",48,128<<10},{"blocked","blocked",24,64<<10},{"native","native",16,64<<10},
}

func TestMA128Scrub(t *testing.T){
 for _,c:=range cases128{t.Run(c.label,func(t *testing.T){
  file,want:=write128(t,c.n,c.w,c.kind)
  seen:=0
  st,rows,e:=verifyPackFileReport(file,func(row packEntry,plain,stored []byte)bool{
   if !bytes.Equal(plain,want[seen])||len(stored)!=int(row.stored){t.Fatalf("callback %d",seen)}
   seen++;return true
  },func(name string,i int,e packEntry,err error){t.Errorf("%s %d: %v",name,i,err)})
  if e!=nil||seen!=c.n||len(rows)!=c.n{t.Fatalf("verify %d: %v",seen,e)}
  seen=0
  _,_,e=verifyPackFileWhile(file,func(_ packEntry,plain,stored []byte)bool{
   if !bytes.Equal(plain,want[seen]){t.Fatal("early callback")}
   seen++;return false
  })
  if !errors.Is(e,errPackNeedsRewrite)||seen!=1{t.Fatal("early stop",seen,e)}
  fmt.Printf("SCRUB128\t%s\t%d\t%d\t%s\n",c.label,c.n,st.size,st.id)
 })}
}
func TestMA128PreviewParity(t *testing.T){
 for n:=0;n<=96;n++{
  for l:=0;l<=96;l++{
   x:=bytes.Repeat([]byte{217},l)
   a:=bufio.NewReaderSize(bytes.NewReader(x),128)
   b:=bufio.NewReaderSize(bytes.NewReader(x),128)
   y:=make([]byte,n);have,e:=io.ReadFull(a,y)
   v,e2:=previewPackPayload(b,n)
   if !bytes.Equal(y[:have],v)||!errors.Is(e,e2){t.Fatal(n,l,have,len(v),e,e2)}
  }
 }
}
func BenchmarkMA128(b *testing.B){
 for _,c:=range cases128{b.Run(c.label,func(b *testing.B){
  f,_:=write128(b,c.n,c.w,c.kind)
  b.ReportAllocs()
  b.SetBytes(int64(c.n*c.w))
  b.ResetTimer()
  for range b.N{if _,_,e:=verifyPackFile(f);e!=nil{b.Fatal(e)}}
 })}
}
