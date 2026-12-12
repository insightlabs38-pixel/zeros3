//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
)

func TestMA2373NativeDictionarySharingOpportunity(t *testing.T){
 g1CDCSpecific(t,"layout")
 osmall,onative:=smallObjectSegments,nativeColdRecords
 smallObjectSegments=false;nativeColdRecords=true
 defer func(){smallObjectSegments=osmall;nativeColdRecords=onative}()
 for _,name:=range []string{"nginx-1.28.3.tar.gz","zstd-1.5.7.tar.gz"}{
  t.Run(name,func(t *testing.T){
   f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),name));mustOK(t,e)
   gz,e:=gzip.NewReader(f);mustOK(t,e)
   corpus,e:=io.ReadAll(io.LimitReader(gz,16<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
   for _,target:=range []int64{512<<10,1536<<10}{
    dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    count:=72;bodySize:=384<<10
    for i:=range count{
     // Use non-identical but overlapping histories; shift group parity so
     // four published versions per key do not have the exact same CAS inputs.
     p:=(i*187127+(i%4)*953)%(len(corpus)-bodySize)
     _,e=s.PutObject("b",fmt.Sprintf("src/family-%02d",i/4),corpus[p:p+bodySize],"application/octet-stream",nil);mustOK(t,e)
    }
    s.sealSegments();mustOK(t,s.Close())
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    rr,e:=repackStore(dir,repackOptions{TargetBytes:target,MaxLivePercent:100,Compress:true,Recompress:true,Tier:"cold"});mustOK(t,e)
    if rr.PacksRewritten==0{t.Fatal("no real native repack")}
    st,e:=OpenStore(dir);mustOK(t,e)
    type stamp struct{ wire []byte;model lzrcModel;pack string }
    byLogical:=map[[32]byte]stamp{}
    exactAcross,differentModel,logicalAcross,records,nativePacks,copies:=0,0,0,0,0,0
    for _,p:=range st.packSnap().packs{
     if p.open||p.tier!=tierCold{continue}
     _,entries,e:=loadPackFile(p.path);mustOK(t,e)
     pf,e:=os.Open(p.path);mustOK(t,e)
     counted:=false
     for _,r:=range entries{
      if r.codec!=packCodecNativeDict{continue}
      counted=true;records++
      wire:=make([]byte,r.stored)
      _,e=pf.ReadAt(wire,int64(r.off));mustOK(t,e)
      proof,e:=decodeNativeDict(wire,r.logical,r.sha);mustOK(t,e)
      if bytes.HasPrefix(proof.logical,[]byte(nativeDictCopyMagic))&&len(proof.logical)>len(proof.value.data){copies++}
      if proof.value.model==nil||sha256.Sum256(proof.logical)!=r.sha{t.Fatal("dictionary identity changed")}
      logical:=sha256.Sum256(proof.value.data)
      if prev,ok:=byLogical[logical];!ok{byLogical[logical]=stamp{wire,*proof.value.model,p.id}}else if prev.pack!=p.id{
       logicalAcross++
       if bytes.Equal(prev.wire,wire){exactAcross++}
       if prev.model!=*proof.value.model{differentModel++}
      }
     }
     pf.Close()
     if counted{nativePacks++}
    }
    mustOK(t,st.Close())
    if records==0||nativePacks<2{t.Fatal("no multiple genuine native-dictionary packs")}
    t.Logf("MA2373 data=%s target=%d native_packs=%d dictionary_records=%d copy_records=%d unique_logical=%d same_logical_across=%d exact_wire_across=%d different_model_across=%d",name,target,nativePacks,records,copies,len(byLogical),logicalAcross,exactAcross,differentModel)
   }
  })
 }
}
