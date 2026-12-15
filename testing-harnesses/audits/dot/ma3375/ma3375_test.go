package main

import(
 "bytes"
 "crypto/sha256"
 "io"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestMA3375CutContinuation(t *testing.T){
 random:=genRandomBytes(3375,2*cdcMaxChunkSize+6000)
 for _,v:=range []byte{0,1,32,255}{
  for _,gap:=range []int{31,32,64,4096,196608,len(random)} {
   d:=bytes.Clone(random)
   for i:=range min(gap,len(d)){d[i]=v}
   for _,bits:=range []uint{1,8,12,16,17,20}{
    for _,h:=range []uint64{0,17,0xbeef00000ca7, ^uint64(0)}{
     mask:=(uint64(1)<<bits)-1
     a,b:=cdcScan(d,h,mask)
     c,e:=cdcScanRepeatedLowMask(d,h,mask)
     if a!=c||b!=e{t.Fatal("scanner changed mathematical state",bits,h,gap,v,a,c,b,e)}
    }
   }
   for _,edge:=range []int{1,31,4096,65536,131071,cdcMaxChunkSize-1}{
    scan,hash:=0,uint64(0)
    for _,n:=range []int{edge,edge+1,cdcMaxChunkSize}{
      a,b,h:=cdcCut(d[:n],scan,hash)
      aa,bb,hh:=cdcCutRepeated(d[:n],scan,hash)
      if a!=aa||b!=bb||h!=hh{t.Fatal("carry tuple changed",edge,n,a,b,h,aa,bb,hh)}
      if a!=0{break}
      scan,hash=b,h
    }
   }
  }
 }
 t.Log("MA3375 exact masks, hashes, constant prefixes and resumed CDC cut tuples")
}

func TestMA3375SignedFreshChunks(t *testing.T){
 for _,repetitive:=range []bool{false,true}{
  body:=genRandomBytes(27,6<<20)
  if repetitive{
   for at:=0;at<len(body);at+=192<<10{
    end:=min(len(body),at+(160<<10))
    clear(body[at:end])
   }
  }
  if cdcTryRepeatedBuffer(body)!=repetitive{t.Fatal("gate test geometry did not select expected mode")}
  var expected [][32]byte
  for rem:=body;len(rem)>0;{
   n:=findCDCBoundary(rem)
   expected=append(expected,sha256.Sum256(rem[:n]));rem=rem[n:]
  }
  l:=newAuthLab(t)
  api,sign:=newTestServerAndSignerFor(t,l.s)
  front:=httptest.NewServer(api)
  key:=front.URL+"/b/chunk-probe"
  req:=mustSignedRequest(t,sign,"PUT",key,body)
  res,e:=front.Client().Do(req);mustOK(t,e)
  _,e=io.Copy(io.Discard,res.Body);mustOK(t,e);mustOK(t,res.Body.Close())
  if res.StatusCode!=http.StatusOK{front.Close();t.Fatal("wrong signed PUT",res.Status)}
  _,m,e:=l.s.headServed("b","chunk-probe");mustOK(t,e)
  if m.chunkCount()!=len(expected){front.Close();t.Fatal("wrong chunks",m.chunkCount(),len(expected))}
  for i,v:=range expected{
   if m.sum(i)!=v{front.Close();t.Fatal("changed chunk identity",i)}
  }
  req=mustSignedRequest(t,sign,"GET",key,nil)
  res,e=front.Client().Do(req);mustOK(t,e)
  got,e:=io.ReadAll(io.LimitReader(res.Body,int64(len(body))+1));mustOK(t,e)
  mustOK(t,res.Body.Close());front.Close()
  if res.StatusCode!=http.StatusOK||!bytes.Equal(body,got){t.Fatal("changed signed bytes",repetitive,len(got))}
 }
 t.Log("MA3375 exact fresh signed repetitive/random bytes and incumbent chunk digests")
}
