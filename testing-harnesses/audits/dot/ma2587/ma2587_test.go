package main
import("bytes";"errors";"io";"math";"reflect";"testing")
type countScanReader struct{r io.Reader;n int64}
func(r *countScanReader)Read(p []byte)(int,error){n,e:=r.r.Read(p);r.n+=int64(n);return n,e}
func TestMA2587ProvisionalSourceSizeBoundsScan(t *testing.T){
 for _,n:=range []int{0,1,cdcMinChunkSize,2*cdcMaxChunkSize+47}{
  p:=genRandomBytes(int64(n+258700),n)
  independent,size,e:=scanSyncReader(bytes.NewReader(p),-1);mustOK(t,e)
  check,bounded,e:=scanSyncReader(bytes.NewReader(p),int64(n));mustOK(t,e)
  if size!=int64(n)||bounded!=size||!reflect.DeepEqual(independent,check){t.Fatal("same file skews exact scan",n)}
  extended:=append(bytes.Clone(p),bytes.Repeat([]byte("x"),2*cdcMaxChunkSize)...)
  seen:=&countScanReader{r:bytes.NewReader(extended)}
  got,total,e:=scanSyncReader(seen,int64(n))
  if !errors.Is(e,errSyncLocalMutation)||total!=0||got!=nil||seen.n!=int64(n)+1{t.Fatalf("grew: n=%d scanned=%d err=%v",n,seen.n,e)}
  got,total,e=scanSyncReader(bytes.NewReader(p),int64(n)+1)
  if !errors.Is(e,errSyncLocalMutation)||total!=0||got!=nil{t.Fatalf("shrank: n=%d err=%v",n,e)}
 }
 _,_,e:=scanSyncReader(bytes.NewReader(nil),math.MaxInt64)
 if !errors.Is(e,errSyncLocalMutation){t.Fatal("huge expected size overflowed",e)}
}
