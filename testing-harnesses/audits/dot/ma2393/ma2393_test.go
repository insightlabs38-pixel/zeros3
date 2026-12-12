package main

import (
 "bytes"
 "crypto/sha256"
 "io"
 "math/rand"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

type ma2393Reader struct{ *bytes.Reader }

func TestMA2393AnchorStaging(t *testing.T) {
 dir:=os.Getenv("LR631_CORPUS");if dir=="" {t.Fatal("set LR631_CORPUS")}
 read:=func(name string)[]byte{b,e:=os.ReadFile(filepath.Join(dir,name));mustOK(t,e);return b}
 rnd:=rand.New(rand.NewSource(2393))
 synthetic:=make([]byte, 8<<20); _,e:=rnd.Read(synthetic);mustOK(t,e)
 dense:=append([]byte(nil),synthetic[:(1<<20)+17]...)
 cases:=[]struct{name string;b []byte;stream,dense bool}{
   {"nginx",read("nginx-1.28.3.tar.gz"),false,false},
   {"zstd",read("zstd-1.5.7.tar.gz"),true,false},
   {"generated",synthetic,false,false},
   {"wide-fallback",dense,false,true},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){
   p:=configuredAuthWParams(2,int64(len(c.b)),authWindowTuning{})
   if c.dense {p=dwDcoreDefaultWParams();p.Workers=2}
   n:=int64(len(c.b)); target:=append([]byte(nil),c.b...)
   for off:=913;off<len(target);off+=41017{target[off]^=71}
   sha:=sha256.Sum256(c.b);expectedTarget:=sha256.Sum256(target)
   var ref []uint64; var refSHA [32]byte;var refReads,refAnchors int64
   var base io.ReaderAt=dwDcore_mem(c.b)
   if c.stream {base=ma2393Reader{bytes.NewReader(c.b)}}
   for r:=0;r<3;r++{for k:=0;k<2;k++{
      mode:=(r+k)%2
      ma2393Packed=mode==1
      runtime.GC();var prev,after runtime.MemStats;runtime.ReadMemStats(&prev)
      ts:=time.Now()
      idx,err:=dwDcoreBuildWIndex(base,n,p.Anchor,p.Workers,&sha);mustOK(t,err)
      dur:=time.Since(ts);runtime.ReadMemStats(&after)
      gotPacked:=idx.tshift>=44
      if gotPacked==c.dense{t.Fatalf("expected wide fallback split gotPacked=%v",gotPacked)}
      if r==0&&k==0 {ref=append([]uint64(nil),idx.table...);refReads=idx.BuildReads;refAnchors=idx.Anchors}
      if !slices.Equal(ref,idx.table)||refReads!=idx.BuildReads||refAnchors!=idx.Anchors||idx.SHA!=sha{t.Fatal("table, read count, anchor count or SHA changed")}
      if r==0 {
         var encoded bytes.Buffer
         _,err=dwDcoreWEncode(&encoded,dwDcore_mem(target),n,base,n,idx,p);mustOK(t,err)
         restored,_,err:=df30Decode(encoded.Bytes(),c.b,p);mustOK(t,err)
         if !bytes.Equal(restored,target){t.Fatal("decoded target differs")}
         encSHA:=sha256.Sum256(encoded.Bytes())
         if k==0 {refSHA=encSHA} else if encSHA!=refSHA{t.Fatal("encoded bytes differ")}
         t.Logf("MA2393 exact mode=%d container=%x target=%x bytes=%d",mode,encSHA,expectedTarget,encoded.Len())
      }
      t.Logf("MA2393 row family=%s rep=%d mode=%d table=%d anchors=%d packedEligible=%v alloc=%d ns=%d", c.name,r,mode,len(idx.table),idx.Anchors,gotPacked,after.TotalAlloc-prev.TotalAlloc,dur.Nanoseconds())
   }}
   ma2393Packed=false
 })}
}
