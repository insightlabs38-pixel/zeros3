package main

import (
 "bytes"
 "compress/flate"
 "encoding/binary"
 "fmt"
 "math/rand/v2"
 "testing"
)

func TestLR960IndependentExponentWindows(t *testing.T){
 versions:=zn7Versions(4001,2)
 arrays:=map[string][]byte{}
 for i,v:=range versions{
   at:=int(binary.LittleEndian.Uint64(v[:8]))+8
   if at>len(v)||(len(v)-at)%2!=0{t.Fatal("unexpected tensor fixture")}
   arrays[fmt.Sprintf("bf16-%d",i)]=v[at:]
 }
 raw:=make([]byte,len(arrays["bf16-0"]))
 rng:=rand.New(rand.NewPCG(0x2814,6))
 for i:=range raw {raw[i]=byte(rng.Uint32())}
 arrays["uniform-control"]=raw
 type frame struct{payload []byte; digest [32]byte; kind byte; size int}
 split:=func(b []byte)[]byte{
   exp,tail:=make([]byte,len(b)/2),make([]byte,len(b)/2)
   for i:=range exp{
     w:=binary.LittleEndian.Uint16(b[2*i:])
     exp[i]=byte(w>>7)
     tail[i]=byte(w&0x7f)|byte(w>>8)&0x80
   }
   code:=xdDeflate(exp,flate.HuffmanOnly)
   h:=binary.LittleEndian.AppendUint32(nil,uint32(len(code)))
   h=append(h,code...)
   return append(h,tail...)
 }
 unpack:=func(x frame)[]byte{
   switch x.kind{
   case 0: return x.payload
   case 1:
     v,e:=xdInflate(x.payload,int64(x.size));mustOK(t,e);return v
   case 2:
     n:=int(binary.LittleEndian.Uint32(x.payload))
     if n<=0||n+4>x.size*4||n+4>len(x.payload){t.Fatal("invalid experiment frame")}
     exp,e:=xdInflate(x.payload[4:n+4],int64(x.size/2));mustOK(t,e)
     tail:=x.payload[4+n:]
     if len(exp)!=len(tail)||len(tail)*2!=x.size{t.Fatal("different word count")}
     out:=make([]byte,x.size)
     for i:=range exp{
        w:=uint16(exp[i])<<7|uint16(tail[i]&0x7f)|uint16(tail[i]&0x80)<<8
        binary.LittleEndian.PutUint16(out[i*2:],w)
     }
     return out
   }
   t.Fatal("unknown experiment codec")
   return nil
 }
 for _,name:=range []string{"bf16-0","bf16-1","uniform-control"}{
  for _,window:=range []int{4<<10,32<<10,256<<10}{
   t.Run(fmt.Sprintf("%s-%d",name,window),func(t *testing.T){
     input:=arrays[name]
     var stock, plane, best []frame
     c:=newPackCompressor()
     for at:=0;at<len(input);at+=window{
       block:=input[at:min(at+window,len(input))]
       p,cod:=c.encodeIndependent(block)
       digest:=sha256Sum(block)
       kind:=byte(0);if cod==packCodecDeflate{kind=1}
       x:=frame{bytes.Clone(p),digest,kind,len(block)}
       z:=frame{split(block),digest,2,len(block)}
       stock=append(stock,x);plane=append(plane,z)
       if !bytes.Equal(unpack(x),block)||!bytes.Equal(unpack(z),block){t.Fatal("base or exponent path changed bits")}
       if len(z.payload)<len(x.payload){best=append(best,z)}else{best=append(best,x)}
     }
     price:=func(xs []frame)int{
        n:=0;for _,h:=range xs{n+=len(h.payload)+41};return n
     }
     var read [3]int
     for k:=range 41{
       lo:=(k*83637)%(len(input)-4096)
       hi:=lo+4096
       for arm,frames:=range [][]frame{stock,plane,best}{
         var out []byte
         for j:=lo/window;j<=(hi-1)/window;j++{
           f:=frames[j]
           raw:=unpack(f)
           if sha256Sum(raw)!=f.digest{t.Fatal("window hash differs")}
           off:=j*window
           out=append(out,raw[max(lo-off,0):min(hi-off,len(raw))]...)
           read[arm]+=len(f.payload)+41
         }
         if !bytes.Equal(out,input[lo:hi]){t.Fatal("scattered read differed")}
       }
     }
     t.Logf("LR960 price shape=%s window=%d stock=%d plane=%d best=%d stockread=%d planeread=%d bestread=%d",name,window,price(stock),price(plane),price(best),read[0],read[1],read[2])
     t.Logf("LR960 exact: %s window=%d immutable bytes and scattered reads",name,window)
   })
  }
 }
}
