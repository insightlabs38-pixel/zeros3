package main

import("testing";"bytes";"os";"encoding/binary";"encoding/json";"time";"fmt";"sort";"math/bits")
type lr403Entry struct {DType string; DataOffsets [2]int `json:"data_offsets"`}
type lr403File struct{raw []byte; base int; rows map[string]lr403Entry}
func lr403Load(t *testing.T, step int) lr403File {
 t.Helper()
 b,e:=os.ReadFile(fmt.Sprintf("../../lr403/fixtures/step%d.safetensors",step));if e!=nil{t.Fatal(e)}
 if len(b)<8 {t.Fatal("missing safe tensor header")}
 n:=binary.LittleEndian.Uint64(b[:8])
 if n>1<<20||n>uint64(len(b)-8){t.Fatal("bad safe tensor header size")}
 var h map[string]lr403Entry
 if e=json.Unmarshal(b[8:8+n],&h);e!=nil{t.Fatal(e)}
 for k,v:=range h {
  if k=="__metadata__"{continue}
  if v.DataOffsets[0]<0||v.DataOffsets[1]<v.DataOffsets[0]||v.DataOffsets[1]>len(b)-int(n)-8{t.Fatal("tensor outside file")}
 }
 return lr403File{b,8+int(n),h}
}
func lr403Ctx(x uint8,n int) int {return int(x)*n/64}
func lr403Part(r uint32, prefix int)(sym,tail int) {
 l:=bits.Len32(r)
 if l==0{return 0,0}
 a:=min(prefix,l-1);tail=l-1-a
 return 1+(l-1)*4+(int(r>>tail)-(1<<a)),tail
}
const lr403Symbols=129
func lr403Encode(typ ncNumcoreDType,r,p []byte,ctx,prefix int)([]byte,int,error) {
 w:=typ.Width();n:=len(r)/w
 ex,eb:=ncNumcoreExps(typ,p)
 hist:=make([][lr403Symbols]uint32,ctx)
 syms:=make([]uint8,n); raw:=make([]byte,0,n*w/2)
 var word uint64;count:=0
 for i:=range n {
  a:=ncNumcoreLE(r,w,i);s,k:=lr403Part(a,prefix)
  syms[i]=uint8(s);hist[lr403Ctx(ex[i],ctx)][s]++
  word|=(uint64(a)&(1<<k-1))<<count;count+=k
  for count>=8{raw=append(raw,byte(word));word>>=8;count-=8}
 }
 if count>0{raw=append(raw,byte(word))}
 o:=[]byte{byte(ctx),byte(prefix),byte(eb)}
 tabs:=make([]*ncNumcore_ransTab,ctx)
 for i:=range hist {
  f:=ncNumcore_normFreqs(hist[i][:]);o=ncNumcore_appendFreqs(o,f)
  var e error;tabs[i],e=ncNumcore_newTab(f);if e!=nil{return nil,0,e}
 }
 hdr:=len(o)
 enc:=ncNumcore_newRansEnc()
 for i:=n-1;i>=0;i-- {
  t,s:=tabs[lr403Ctx(ex[i],ctx)],syms[i];enc.put(i&1,uint32(t.freq[s]),uint32(t.start[s]))
 }
 o=binary.AppendUvarint(o,uint64(len(raw)));o=append(o,enc.finish()...);o=append(o,raw...)
 return o,hdr,nil
}
func lr403Decode(typ ncNumcoreDType,buf,p []byte)([]byte,error) {
 w:=typ.Width();n:=len(p)/w
 if len(buf)<3{return nil,ioTypeErr()}
 ctx,prefix,eb:=int(buf[0]),int(buf[1]),int(buf[2]);pos:=3
 ex,actual:=ncNumcoreExps(typ,p)
 if actual!=eb||(ctx!=1&&ctx!=4&&ctx!=8&&ctx!=16)||prefix<0||prefix>2{return nil,ioTypeErr()}
 tabs:=make([]*ncNumcore_ransTab,ctx)
 for i:=range tabs {
  f,k,e:=ncNumcore_readFreqs(buf[pos:],lr403Symbols);if e!=nil{return nil,e};pos+=k
  tabs[i],e=ncNumcore_newTab(f);if e!=nil{return nil,e}
 }
 rl,k:=binary.Uvarint(buf[pos:]);if k<=0{return nil,ioTypeErr()};pos+=k
 enc,j,e:=ncNumcore_newRansDec(buf[pos:]);if e!=nil{return nil,e};pos+=j
 raw:=buf[pos:];if uint64(len(raw))!=rl{return nil,ioTypeErr()}
 out:=make([]byte,n*w)
 var acc uint64;ac,pos:=0,0
 for i:=range n {
  s,e:=enc.get(i&1,tabs[lr403Ctx(ex[i],ctx)]);if e!=nil{return nil,e}
  var r uint32
  if s>0{
   l:=(s-1)/4+1;v:=(s-1)%4
   if l>8*w{return nil,ioTypeErr()}
   a:=min(prefix,l-1);tail:=l-1-a
   if v>=1<<a{return nil,ioTypeErr()}
   for ac<tail {
    if pos>=len(raw){return nil,ioTypeErr()}
    acc|=uint64(raw[pos])<<ac;pos++;ac+=8
   }
   r=uint32(uint64(1)<<(l-1)|uint64(v)<<tail|acc&(1<<tail-1))
   acc>>=tail;ac-=tail
  }
  ncNumcorePutLE(out,w,i,r)
 }
 return out,nil
}
func ioTypeErr()error{return fmt.Errorf("experimental prefix stream invalid")}

func TestLR403CheckpointWindows(t *testing.T) {
 for _,pair:=range [][2]int{{1000,2000},{100000,101000}} {
  a,b:=lr403Load(t,pair[0]),lr403Load(t,pair[1]);var keys []string
  for k,q:=range b.rows {
   x,ok:=a.rows[k]
   if ok&&q.DType=="F16"&&x==q&&q.DataOffsets[1]-q.DataOffsets[0]>=32<<10 {keys=append(keys,k)}
  }
  sort.Strings(keys);if len(keys)<6{t.Fatal("missing aligned model tensors")}
  for _,win:=range []int{32<<10,128<<10,256<<10} {
   for ix,k:=range keys {
    // Stratify every third aligned tensor plus the large embeddings.
    if ix%3!=0&&k!="gpt_neox.embed_in.weight"&&k!="embed_out.weight"{continue}
    x:=a.rows[k];length:=x.DataOffsets[1]-x.DataOffsets[0]
    for _,off:=range []int{0,((length-min(win,length))/2)&^1} {
     n:=min(win,length-off);if n<4096{continue}
     xx,yy:=a.base+x.DataOffsets[0]+off,b.base+x.DataOffsets[0]+off
     pred,target:=a.raw[xx:xx+n],b.raw[yy:yy+n]
     d:=ncNumcoreDF16
     r:=ncNumcoreMakeResidual(ncNumcoreRKey,2,target,pred)
     t0:=time.Now();p:=ncNumcoreNRCEncode(d,r,pred);enc:=time.Since(t0).Nanoseconds()
     t0=time.Now();s,e:=ncNumcoreNRCDecode(d,p,pred,n/2);dec:=time.Since(t0).Nanoseconds()
     if e!=nil||!bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey,2,s,pred),target){t.Fatal("incumbent failed exact proof",e)}
     xar:=ncNumcoreMakeResidual(ncNumcoreRXor,2,target,pred)
     t.Logf("LR403 pair=%d win=%d tensor=%s off=%d n=%d arm=stock bytes=%d hdr=0 enc=%d dec=%d xor_deflate=%d",pair[0],win,k,off,n,len(p),enc,dec,dwDcore_deflateLen(&dwDcore_flatePool,xar))
     for _,c:=range [][2]int{{1,2},{4,0},{4,1},{4,2},{8,2},{16,2}} {
      t0:=time.Now();z,h,e:=lr403Encode(d,r,pred,c[0],c[1]);enc:=time.Since(t0).Nanoseconds();if e!=nil{t.Fatal(e)}
      t0=time.Now();out,e:=lr403Decode(d,z,pred);dec:=time.Since(t0).Nanoseconds()
      if e!=nil||!bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey,2,out,pred),target){t.Fatal("alternative failed exact proof",e)}
      t.Logf("LR403 pair=%d win=%d tensor=%s off=%d n=%d arm=c%dp%d bytes=%d hdr=%d enc=%d dec=%d xor_deflate=0",pair[0],win,k,off,n,c[0],c[1],len(z),h,enc,dec)
     }
    }
   }
  }
 }
}
