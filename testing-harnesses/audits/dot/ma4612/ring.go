package main
import ("bytes";"crypto/sha256";"hash";"testing")

type tailRing4612 struct{h hash.Hash;b []byte;off,n int}

func(w *tailRing4612)Write(p []byte)(int,error){
 w.h.Write(p)
 if len(w.b)==0{return len(p),nil}
 if len(p)>=len(w.b){
  copy(w.b,p[len(p)-len(w.b):])
  w.off,w.n=0,len(w.b)
  return len(p),nil
 }
 n:=copy(w.b[w.off:],p)
 copy(w.b,p[n:])
 w.off=(w.off+len(p))%len(w.b)
 w.n=min(w.n+len(p),len(w.b))
 return len(p),nil
}

func(w *tailRing4612)end(n int)[]byte{
 if n<=0||n>w.n{return nil}
 p:=w.off-n
 if p<0{p+=len(w.b)}
 if p+n<=len(w.b){return w.b[p:p+n:p+n]}
 out:=make([]byte,n)
 k:=copy(out,w.b[p:])
 copy(out[k:],w.b[:n-k])
 return out
}

func TestMA4612TailRingExact(t *testing.T){
 stream:=make([]byte,3<<20+9167)
 for i:=range stream{stream[i]=byte(i*71+i/13+i/(1<<17))}
 sum:=sha256.Sum256(stream)
 for _,size:=range []int{0,16,127,32768,1<<20}{
  for _,step:=range []int{6553,32768,600077,2<<20}{
   w:=&tailRing4612{h:sha256.New(),b:make([]byte,size)}
   for i:=0;i<len(stream);i+=step{
    part:=stream[i:min(i+step,len(stream))];n,e:=w.Write(part)
    if e!=nil||n!=len(part){t.Fatal("writer result",e,n)}
   }
   if !bytes.Equal(w.h.Sum(nil),sum[:]){t.Fatal("stream digest changed")}
   for _,n:=range []int{1,16,37,127,size-1,size,size+1}{
    a:=w.end(n)
    if n>0&&n<=size{
     if !bytes.Equal(a,stream[len(stream)-n:]){t.Fatal("different retained tail",size,step,n)}
    }else if a!=nil{t.Fatal("returned invalid tail",size,step,n)}
   }
  }
 }
}
