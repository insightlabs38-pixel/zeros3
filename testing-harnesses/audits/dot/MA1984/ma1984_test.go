package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "hash"
 "io"
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

type ma1984Tail struct {
 h hash.Hash
 buf []byte
 pos,n int
 capacity int
}
func (w *ma1984Tail) Write(b []byte)(int,error){
 w.h.Write(b)
 size:=len(b)
 if size==0||w.capacity==0{return size,nil}
 if w.buf==nil{w.buf=make([]byte,w.capacity)}
 if size>=len(w.buf){
  copy(w.buf,b[size-len(w.buf):]);w.pos=0;w.n=len(w.buf)
  return size,nil
 }
 k:=copy(w.buf[w.pos:],b)
 copy(w.buf,b[k:])
 w.pos=(w.pos+size)%len(w.buf)
 w.n=min(w.n+size,len(w.buf))
 return size,nil
}
func (w *ma1984Tail) suffix(n,prior int)[]byte{
 if n<0||prior<0||n+prior>w.n{panic("invalid suffix")}
 if n==0{return nil}
 end:=(w.pos+len(w.buf)-prior)%len(w.buf)
 start:=(end+len(w.buf)-n)%len(w.buf)
 if n<=len(w.buf)-start{return w.buf[start:start+n]}
 out:=make([]byte,n)
 k:=copy(out,w.buf[start:]);copy(out[k:],w.buf)
 return out
}
func ma1984Fixture(t *testing.T,b []byte,n,parts int)([]byte,[]remoteBundleMember){
 data:=make([]byte,n)
 for i:=0;i<n;{i+=copy(data[i:],b)}
 if parts==1{return data,nil}
 members:=make([]remoteBundleMember,parts)
 for i:=range members{
  a,z:=n*i/parts,n*(i+1)/parts
  // IDs are the per-fixture member payload SHA-256; equal-size members
  // are distinct because their source spans differ on these fixtures.
  d:=sha256.Sum256(data[a:z])
  members[i]=remoteBundleMember{ID:fmt.Sprintf("%x",d),Offset:int64(a),Size:int64(z-a)}
 }
 tr,e:=json.Marshal(remoteBundleTrailer{Members:members});if e!=nil{t.Fatal(e)}
 data=append(data,tr...)
 data=binary.LittleEndian.AppendUint64(data,uint64(len(tr)))
 return append(data,remoteBundleMagic...),members
}
func ma1984Decode(t *testing.T,footer []byte,body func(int)[]byte,want []remoteBundleMember){
 t.Helper()
 var tr remoteBundleTrailer
 if string(footer[8:])!=remoteBundleMagic{t.Fatal("bad terminal magic")}
 n:=int(binary.LittleEndian.Uint64(footer[:8]))
 if err:=json.Unmarshal(body(n),&tr);err!=nil||!slices.Equal(tr.Members,want){t.Fatalf("exact trailer mismatch %v",err)}
}
func ma1984CPU()time.Duration{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1984RemoteTailWork(t *testing.T){
 b,e:=os.ReadFile(os.Getenv("MA1984_CORPUS"));if e!=nil||len(b)<1<<20{t.Fatal(e,len(b))}
 b=b[:1<<20]
 for _,cand:=range []struct{name string;n,parts int}{
  {"pack",(16<<20)+1123,1},{"short-bundle",163840,3},{"wide-bundle",(16<<20)+781319,253},
 }{
  data,members:=ma1984Fixture(t,b,cand.n,cand.parts)
  want:=sha256.Sum256(data)
  for _,chunk:=range []int{4096,32768,(1<<20)+253}{
   for p:=range 4{
    for k:=range 2{
     mode:=(p+k)%2
     runtime.GC()
     var a,z runtime.MemStats
     runtime.ReadMemStats(&a)
     c:=ma1984CPU()
     var h hash.Hash
     var w io.Writer
     var stock *tailWriter
     var next *ma1984Tail
     h=sha256.New()
     if mode==0{stock=&tailWriter{h:h,max:1<<20}; w=stock
     }else if cand.parts==1 {w=h
     }else {next=&ma1984Tail{h:h,capacity:min(len(data),1<<20)};w=next}
     for p:=0;p<len(data);{
      let:=data[p:min(len(data),p+chunk)]
      n,e:=w.Write(let)
      if n!=len(let)||e!=nil{t.Fatalf("writer result %d %v",n,e)}
      p+=n
     }
     var tailCap int
     if cand.parts>1 {
      if mode==0 {
       end:=len(stock.tail);s:=stock.tail[max(0,end-(1<<20)):]
       ma1984Decode(t,s[len(s)-16:],func(n int)[]byte{return s[len(s)-16-n:len(s)-16]},members)
      }else{
       ma1984Decode(t,next.suffix(16,0),func(n int)[]byte{return next.suffix(n,16)},members)
      }
     }
     if stock!=nil{tailCap=cap(stock.tail)}
     if next!=nil{tailCap=cap(next.buf)}
     if !bytes.Equal(h.Sum(nil),want[:]){t.Fatal("whole digest mismatch")}
     cpu:=ma1984CPU()-c
     runtime.ReadMemStats(&z)
     t.Logf("MA1984 row %s chunk=%d pair=%d mode=%d object=%d tail_cap=%d cpu_ns=%d alloc=%d",cand.name,chunk,p,mode,len(data),tailCap,cpu.Nanoseconds(),z.TotalAlloc-a.TotalAlloc)
    }
   }
  }
 }
}
