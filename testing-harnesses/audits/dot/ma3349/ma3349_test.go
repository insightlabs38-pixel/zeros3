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
     var warm,stockCodecCounts [4]int
     ma3340Arm.Store(arm)
     c:=newPackCompressor()
     for _,r:=range rows[:min(64,len(rows))]{
      _,codec:=c.encodeIndependent(r);warm[codec]++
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
