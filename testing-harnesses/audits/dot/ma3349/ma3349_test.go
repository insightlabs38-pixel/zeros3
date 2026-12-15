package main

import (
 "archive/tar"
 "bytes"
 "compress/flate"
 "compress/gzip"
 "crypto/sha256"
 "encoding/binary"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

func ma3349Records(t *testing.T,path string) [][]byte {
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 rd:=tar.NewReader(gz)
 var rows [][]byte
 for {
  h,e:=rd.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<32||h.Size>packPresetMaxRecord{continue}
  p:=make([]byte,h.Size);_,e=io.ReadFull(rd,p);mustOK(t,e)
  rows=append(rows,p)
 }
 if len(rows)<100{t.Fatal("insufficient actual small files",len(rows))}
 return rows
}

// Lower bound only: every emitted token consumes at least a bit. A
// prefix code with three or more live symbols cannot have two one-bit codes.
func ma3353HuffLower(freq []int32)int{
 n,total,heavy:=0,0,0
 for _,f:=range freq{
  if f>0{n++;total+=int(f);heavy=max(heavy,int(f))}
 }
 if n>2{return 2*total-heavy}
 return total
}

func ma3353PriceGate(t *testing.T,c *packCompressor,rows [][]byte) {
 fSure,bothReject,actualFixed:=0,0,0
 for _,r:=range rows{
  p,codec:=c.encodeIndependent(r)
  enc:=c.pd
  if enc==nil||enc.fixedBias!=0{t.Fatal("bound needs natural production encoder")}
  extra,bits:=0,3
  for i,f:=range enc.lf {
   if i>=257&&f>0{_,x,_:=pdLenCode(pdLenBase(i-257));extra+=x*int(f)}
   bits+=int(f)*int(pdFixedLL[i])
  }
  for i,f:=range enc.df{
   if i>=4{extra+=int(f)*((i>>1)-1)}
   bits+=int(f)*5
  }
  // Dynamic: >=29 bits before its code-length RLE, plus >=16 bits
  // for at least 259 positions (the most efficient RLE is <=138
  // zeros per >=8 bits). Payload extra bits are common.
  dyn:=45+extra+ma3353HuffLower(enc.lf[:])+ma3353HuffLower(enc.df[:])
  fixedBytes,dynLower:=(extra+bits+7)/8,(dyn+7)/8
  limit:=len(r)-max(1,len(r)/16)
  fixed:=codec==packCodecDeflate&&p[0]>>1&3==1
  if fixed{actualFixed++}
  if fixedBytes<=dynLower{
   fSure++
   if fixedBytes<=limit&&!fixed||fixedBytes>limit&&codec!=packCodecRaw{
    t.Fatal("fixed lower-bound contradicted the actual emitted block")
   }
  }
  if fixedBytes>limit&&dynLower>limit{
   bothReject++
   if codec!=packCodecRaw{t.Fatal("rejection lower-bound contradicted actual output")}
  }
 }
 t.Logf("MA3353 exact bound model: files=%d natural_fixed=%d forced_fixed_decisions=%d both_reject=%d",len(rows),actualFixed,fSure,bothReject)
}

func TestMA3349RealPackEncoder(t *testing.T) {
 defer ma3340Arm.Store(0)
 for _,family:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(family,func(t *testing.T){
   rows:=ma3349Records(t,filepath.Join(os.Getenv("MA3349_INPUT"),family+".tar.gz"))
   rounds:=4
   if os.Getenv("MA3349_RACE")=="1"{rounds=1}
   var want [32]byte
   var outLens [4]int
   for round:=range rounds {
    for slot,arm:=range []int32{0,1,2,3}{
     var stockCodecCounts [4]int
     ma3340Arm.Store(arm)
     c:=newPackCompressor()
     for _,r:=range rows[:min(64,len(rows))]{
      _,_=c.encodeIndependent(r)
     }
     h:=sha256.New()
     var metric [9]byte
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     now:=time.Now()
     fixed,total:=0,0
     for _,r:=range rows{
      p,codec:=c.encodeIndependent(r)
      if codec==packCodecDeflate&&p[0]>>1&3==1 {fixed++}
      metric[0]=codec;binary.LittleEndian.PutUint64(metric[1:],uint64(len(p)))
      h.Write(metric[:]);h.Write(p)
      total+=len(p)
      stockCodecCounts[codec]++
     }
     ns:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&b)
     got:=[32]byte(h.Sum(nil))
     if round==0&&slot==0 {want=got;outLens=stockCodecCounts}
     if want!=got||outLens!=stockCodecCounts{t.Fatal("physical record payload changed",round,arm)}
     t.Logf("MA3349 sample round=%d arm=%d eligible_files=%d deflate=%d fixed=%d payload_bytes=%d ns=%d allocated=%d sum=%x",round,arm,len(rows),stockCodecCounts[packCodecDeflate],fixed,total,ns,b.TotalAlloc-a.TotalAlloc,got)
     // Standalone Go inflate, size pricing, and normal corpus samples checked
     // outside the timed loop in the ordinary and race lanes.
     if round==0&&slot==0{ma3353PriceGate(t,c,rows)}
     if round==0{
      for i:=0;i<len(rows);i+=max(1,len(rows)/100){
       r:=rows[i]
       p,codec:=c.encodeIndependent(r)
       if int64(len(p))!=packPriceLen(r){t.Fatal("planner length differs",i,codec)}
       if codec==packCodecDeflate{
        fr:=flate.NewReader(bytes.NewReader(p));out,e:=io.ReadAll(fr);mustOK(t,e);mustOK(t,fr.Close())
        if !bytes.Equal(out,r){t.Fatal("decoded file differs",i)}
       }else if !bytes.Equal(r,p){t.Fatal("raw file differs",i)}
      }
     }
    }
   }
  })
 }
 t.Log("MA3349 exact real independent pack payloads, planner lengths and decoded bytes")
}
