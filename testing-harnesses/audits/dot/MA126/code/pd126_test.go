package main

import (
 "bytes"
 "compress/flate"
 "fmt"
 "io"
 "math/rand"
 "os"
 "strings"
 "testing"
)

func pd126Data() [][]byte {
 rng:=rand.New(rand.NewSource(126))
 var out [][]byte
 for _,n:=range []int{0,1,4,7,15,24,64,192,511,768,1024,2048,4096,37911,68000}{
  for mode:=0;mode<5;mode++{
   x:=make([]byte,n)
   switch mode{
   case 0: rng.Read(x)
   case 1: copy(x,bytes.Repeat([]byte("aaBabca \x00"),(n+8)/9))
   case 2: for i:=range x{x[i]=byte(rng.Intn(5))}
   case 3: for i:=range x{x[i]=byte(i%251)}
   case 4: copy(x,bytes.Repeat([]byte("objects/pack/abc-012345\tmetadata\n"),n/30+1))
   }
   out=append(out,x)
  }
 }
 if files:=os.Getenv("PD126_INPUTS");files!=""{
  for _,f:=range strings.Split(files,":"){x,e:=os.ReadFile(f);if e!=nil{panic(e)}
   for i:=range 60{n:=[]int{24,64,128,512,768,1024,4096}[i%7];k:=(i*12893)%(len(x)-n+1);out=append(out,x[k:k+n])}
  }
 }
 return out
}

func TestPD126Exact(t *testing.T) {
 rows:=pd126Data()
 dict:=bytes.Repeat([]byte("pack/abc-01234 objects/ metadata\n"),1187)
 contexts:=[][]byte{nil,dict[:17],dict[:16384],dict}
 var a stockPDEncoder
 var b pdEncoder
 trials:=0; admitted:=0
 for j,y:=range contexts{
  var x0 *stockPDContext;var x1 *pdContext
  if y!=nil{x0=newStockPDContext(y);x1=newPDContext(y)}
  for i,r:=range rows{
   all,ok:=a.Encode(nil,x0,r,len(r)+4096);if !ok{t.Fatal("unbounded rejection")}
   oracleLen:=len(all)
   for _,limit:=range []int{-1,0,len(r)-max(1,len(r)/16),oracleLen-1,oracleLen,oracleLen+1}{
    original,oa:=a.Encode([]byte{19,31,59},x0,r,limit)
    candidate,ob:=b.Encode([]byte{19,31,59},x1,r,limit)
    if oa!=ob||!bytes.Equal(candidate,original){t.Fatalf("context %d row %d len %d limit %d: %t/%t bytes %d/%d",j,i,len(r),limit,oa,ob,len(original),len(candidate))}
    if e,yes:=any(&b).(interface{Size(*pdContext,[]byte,int)(int,bool)});yes{
     n,good:=e.Size(x1,r,limit)
     if n!=oracleLen||good!=oa{t.Fatalf("size parity ctx %d row %d len %d limit %d outcome %d/%t vs %d/%t",j,i,len(r),limit,n,good,oracleLen,oa)}
    }
    trials++
   }
   if len(r)<=packPresetMaxRecord{
    want:=len(r);if oracleLen<=len(r)-max(1,len(r)/16){want=oracleLen}
    if j==0&&packPriceLen(r)!=int64(want){t.Fatalf("published price row %d",i)}
   }
   if i%11==0{
    z:=flate.NewReaderDict(bytes.NewReader(all),y);v,e:=io.ReadAll(z);z.Close()
    if e!=nil||!bytes.Equal(v,r){t.Fatalf("stdlib roundtrip row %d: %v",i,e)}
    actual:=make([]byte,len(r));e=inflateExact(actual,all,y)
    if e!=nil||!bytes.Equal(actual,r){t.Fatalf("engine roundtrip row %d: %v",i,e)}
    admitted++
   }
  }
 }
 fmt.Printf("PD126\t%d\t%d\t%d\n",len(rows),trials,admitted)
}

func TestPD126Epoch(t *testing.T){
 var a stockPDEncoder
 var b pdEncoder
 var dst0,dst1 []byte
 cases:=[][]byte{[]byte("aaaaabaaaaabaaaaab"),[]byte("0123cccccc0123eeeeee"),[]byte("x"),nil}
 for i:=range 66000{
  v:=cases[i%4]
  x,o:=a.Encode(dst0[:0],nil,v,64)
  y,k:=b.Encode(dst1[:0],nil,v,64)
  if o!=k||!bytes.Equal(x,y){t.Fatal(i)}
  dst0,dst1=x,y
 }
}

func BenchmarkPD126(b *testing.B){
 rows:=pd126Data()
 for _,n:=range []int{24,64,192,768,4096}{
  list:=make([][]byte,0)
  for _,x:=range rows{if len(x)==n{list=append(list,x)}}
  b.Run(fmt.Sprintf("price/%d",n),func(b *testing.B){b.ReportAllocs();b.SetBytes(int64(n));for i:=range b.N{_ = packPriceLen(list[i%len(list)])}})
  for _,mode:=range []string{"plain","context"}{
   b.Run(fmt.Sprintf("%s/%d",mode,n),func(b *testing.B){
    var c *pdContext
    if mode=="context"{c=newPDContext(bytes.Repeat([]byte("objects/pack/abc-012345\tmetadata\n"),512))}
    var e pdEncoder;dst:=make([]byte,0,n+512)
    b.ReportAllocs();b.SetBytes(int64(n));b.ResetTimer()
    for i:=range b.N{dst,_=e.Encode(dst[:0],c,list[i%len(list)],n-max(1,n/16))}
   })
  }
 }
}
