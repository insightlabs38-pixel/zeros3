package main

import("testing";"bytes";"encoding/binary";"sort";"time";"fmt")

func lr405Word(b []byte,i int)uint16{return binary.LittleEndian.Uint16(b[2*i:])}
func lr405Sym(b []byte,i,pair int)int{
 v:=int(lr405Word(b,pair*i)>>10)&31
 if pair==2 {v=v<<5|int(lr405Word(b,pair*i+1)>>10)&31}
 return v
}
func lr405Book(b []byte,pair int)([]uint16,int){
 cnt:=make([]uint32,1<<(5*pair))
 for i:=range len(b)/(2*pair){cnt[lr405Sym(b,i,pair)]++}
 f:=ncNumcore_normFreqs(cnt)
 exact:=ncNumcore_appendFreqs(nil,f)
 return f,len(exact)
}
func lr405Encode(b []byte,pair int,frozen []uint16)(payload []byte,ok bool){
 f:=frozen
 if f==nil {f,_=lr405Book(b,pair)}
 tab,e:=ncNumcore_newTab(f);if e!=nil{panic(e)}
 out:=[]byte{byte(pair)}
 if frozen==nil{out=ncNumcore_appendFreqs(out,f)}else {out=append(out,0,0)}
 enc:=ncNumcore_newRansEnc()
 for i:=len(b)/(2*pair)-1;i>=0;i-- {
  s:=lr405Sym(b,i,pair)
  if f[s]==0{return nil,false}
  enc.put(i&1,uint32(f[s]),uint32(tab.start[s]))
 }
 out=append(out,enc.finish()...)
 var a uint64;used:=0
 for i:=range len(b)/2 {
  w:=lr405Word(b,i);raw:=uint64(w&1023|w>>5&1024)
  a|=raw<<used;used+=11
  for used>=8 {out=append(out,byte(a));a>>=8;used-=8}
 }
 if used>0 {out=append(out,byte(a))}
 return out,true
}
func lr405Decode(b []byte,n int,frozen []uint16)([]byte,error){
 if len(b)<1{return nil,fmt.Errorf("no pair width")}
 p:=int(b[0]);pos:=1
 if p!=1&&p!=2{return nil,fmt.Errorf("pair width")}
 f:=frozen
 if f==nil {
  v,k,e:=ncNumcore_readFreqs(b[pos:],1<<(5*p));if e!=nil{return nil,e};pos+=k;f=v
 }else {pos+=2}
 tab,e:=ncNumcore_newTab(f);if e!=nil{return nil,e}
 dec,k,e:=ncNumcore_newRansDec(b[pos:]);if e!=nil{return nil,e};pos+=k
 raw:=b[pos:];if len(raw)!=(11*n+7)/8{return nil,fmt.Errorf("raw tail size")}
 out:=make([]byte,2*n)
 var a uint64;bits,ix:=0,0
 write:=func(exp,i int)error{
  for bits<11 {
   if ix>=len(raw){return fmt.Errorf("raw tail length")}
   a|=uint64(raw[ix])<<bits;bits+=8;ix++
  }
  v:=uint16(a&2047);a>>=11;bits-=11
  x:=v&1023|uint16(exp)<<10|(v&1024)<<5
  binary.LittleEndian.PutUint16(out[i*2:],x)
  return nil
 }
 for j:=range n/p {
  s,e:=dec.get(j&1,tab);if e!=nil{return nil,e}
  if p==1 {if e:=write(s,j);e!=nil{return nil,e}} else {
   if e:=write(s>>5,j*2);e!=nil{return nil,e}
   if e:=write(s&31,j*2+1);e!=nil{return nil,e}
  }
 }
 return out,nil
}
func TestLR405ExactExponentBooks(t *testing.T){
 for _,z:=range [][2]int{{1000,2000},{100000,101000}}{
  p,b:=lr403Load(t,z[0]),lr403Load(t,z[1])
  var keys []string
  for k,v:=range b.rows {if v.DType=="F16"&&p.rows[k]==v&&v.DataOffsets[1]-v.DataOffsets[0]>=32<<10 {keys=append(keys,k)}}
  sort.Strings(keys)
  for _,n:=range []int{4<<10,32<<10,128<<10,256<<10}{
   for k,name:=range keys {
    if k%3!=0&&name!="gpt_neox.embed_in.weight"&&name!="embed_out.weight"{continue}
    v:=b.rows[name];length:=v.DataOffsets[1]-v.DataOffsets[0]
    off:=b.base+v.DataOffsets[0];p0:=p.base+v.DataOffsets[0]
    train:=p.raw[p0:p0+min(length,512<<10)]
    for _,pair:=range []int{1,2}{
     start:=time.Now();f,book:=lr405Book(train,pair);setup:=time.Since(start).Nanoseconds()
     for j:=range 3 {
      from:=(j*(length-min(length,n))/2)&^3
      to:=from+(min(n,length-from)&^3)
      x:=b.raw[off+from:off+to]
      at:=time.Now();stock,good:=ncNumcoreFPEEncode(ncNumcoreDF16,x);stockNS:=time.Since(at).Nanoseconds()
      ref:=len(x)
      if good&&len(stock)<len(x){
       ref=len(stock);y,e:=ncNumcoreFPEDecode(ncNumcoreDF16,stock,len(x)/2);if e!=nil||!bytes.Equal(x,y){t.Fatal("stock disagrees",e)}
      }
      for _,shared:=range []bool{false,true}{
       var bookf []uint16;if shared{bookf=f}
       at=time.Now();o,ok:=lr405Encode(x,pair,bookf);enc:=time.Since(at).Nanoseconds()
       size:=ref;use:=false
       if ok {
        y,e:=lr405Decode(o,len(x)/2,bookf);if e!=nil||!bytes.Equal(x,y){t.Fatalf("pair%d shared%v dtype drift %v",pair,shared,e)}
        if len(o)<ref{size=len(o);use=true}
       }
       t.Logf("LR405 step=%d win=%d tensor=%s idx=%d shared=%v pair=%d n=%d wire=%d base=%d used=%v eligible=%v book=%d setup=%d ns=%d stockns=%d",z[1],n,name,j,shared,pair,len(x),size,ref,use,ok,book,setup,enc,stockNS)
      }
     }
    }
   }
  }
 }
}
