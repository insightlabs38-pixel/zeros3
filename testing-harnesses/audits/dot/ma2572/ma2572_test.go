package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"errors";"fmt";"io";"maps";"os";"path";"slices";"strings";"testing";"time")
type ma2572Row struct{ body []byte; prefix,ext string }
type ma2572Archive struct{ bySHA map[[32]byte]ma2572Row; order [][32]byte }
func ma2572Read(t *testing.T,name string)ma2572Archive{
 f,e:=os.Open(name);mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close()
 tr:=tar.NewReader(z)
 out:=ma2572Archive{bySHA:map[[32]byte]ma2572Row{}}
 for{
  h,e:=tr.Next()
  if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<=0{continue}
  name:=h.Name
  if _,tail,ok:=strings.Cut(name,"/");ok{name=tail}
  top,_,ok:=strings.Cut(name,"/");if !ok{top="-"}
  for offset:=int64(0);offset<h.Size;{
   b:=make([]byte,min(int64(packPresetMaxRecord),h.Size-offset));_,e=io.ReadFull(tr,b);mustOK(t,e)
   offset+=int64(len(b));sha:=sha256.Sum256(b)
   if _,ok=out.bySHA[sha];ok{continue}
   out.bySHA[sha]=ma2572Row{b,top,strings.ToLower(path.Ext(name))}
   out.order=append(out.order,sha)
  }
 }
 return out
}
func TestMA2572NativePresetPackGrouping(t *testing.T){
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 old,newer:=ma2572Read(t,os.Getenv("MA2572_TRAIN")),ma2572Read(t,os.Getenv("MA2572_TARGET"))
 wanted:=make([][32]byte,0,len(newer.order))
 for _,sha:=range newer.order{if _,seen:=old.bySHA[sha];!seen{wanted=append(wanted,sha)}}
 if len(wanted)<1000{t.Fatalf("need a material changed-record fixture, got %d",len(wanted))}
 read:=func(sha [32]byte)([]byte,error){r,ok:=newer.bySHA[sha];if !ok{return nil,errors.New("missing fixture record")};return r.body,nil}
 fail:=func(_ compactCandidate,e error)error{return e}
 for _,packCap:=range []int64{2<<20,8<<20}{
  for _,mode:=range []string{"independent","global","parent","ext"}{
   groups:=map[string][]compactCandidate{}
   for _,sha:=range wanted{
    r:=newer.bySHA[sha]
    k:="all";if mode=="parent"{k=r.prefix}else if mode=="ext"{k=r.ext}
    groups[k]=append(groups[k],compactCandidate{sum:sha,size:int64(len(r.body))})
   }
   var sizes,allocated,dictBytes int64
   packs,preset,pages:=0,0,0
   seen:=map[[32]byte]bool{}
   start:=time.Now();var codeNS int64
   for _,k:=range slices.Sorted(maps.Keys(groups)){
    all:=groups[k]
    for len(all)>0{
     n,charge:=0,int64(packFixedBytes)
     for n<len(all)&&charge+all[n].size+packRecordBytes<=packCap{charge+=all[n].size+packRecordBytes;n++}
     if n<1{t.Fatal("fixture does not fit a single record")}
     comp:=newPackCompressor();comp.noAutoPreset=mode=="independent"
     encodeStart:=time.Now()
     staged,_,err:=s.stagePack(tierHot,all[:n],read,fail,comp);mustOK(t,err)
     codeNS+=time.Since(encodeStart).Nanoseconds()
     info,entries,err:=verifyPackFileWhile(staged,func(en packEntry, body, stored []byte)bool{
      if isPackDict(en.codec){return true}
      want,ok:=newer.bySHA[en.sha]
      if !ok||!bytes.Equal(want.body,body)||seen[en.sha]{
       t.Errorf("physical pack proved a different body for %x",en.sha);return false
      }
      seen[en.sha]=true
      return true
     });mustOK(t,err)
     packs++;sizes+=info.size;allocated+=allocatedBytes(staged)
     for _,en:=range entries{if en.codec==packCodecPreset{preset++};if isPackDict(en.codec){dictBytes+=int64(en.stored);pages++}}
     mustOK(t,os.Remove(staged));all=all[n:]
    }
   }
   if len(seen)!=len(wanted){t.Fatal(fmt.Sprintf("restored %d of %d records",len(seen),len(wanted)))}
   t.Logf("MA2572 mode=%s pack_budget=%d rows=%d packs=%d preset_rows=%d dict_records=%d dict_stored=%d logical_pack_bytes=%d physical_pack_bytes=%d encode_ns=%d total_ns=%d",mode,packCap,len(seen),packs,preset,pages,dictBytes,sizes,allocated,codeNS,time.Since(start).Nanoseconds())
  }
 }
}
