package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"os";"testing";"maps")
type ma1136Case struct{key,uuid string;data []byte;n int}
func ma1136Publish(t *testing.T,s *Store,n,seed int)ma1136Case{
 t.Helper()
 key:=fmt.Sprintf("irregular-%04d.bin",n)
 d:=&repDesc{}
 var data []byte
 for i:=0;i<n;i++{
  width:=5632+(i*i*23+i*687+seed*991)%9959
  chunk:=make([]byte,width)
  for j:=0;j<width;j+=32{
   var b [24]byte
   binary.LittleEndian.PutUint64(b[:8],uint64(i))
   binary.LittleEndian.PutUint64(b[8:16],uint64(j))
   binary.LittleEndian.PutUint64(b[16:],uint64(seed))
   z:=sha256.Sum256(b[:])
   copy(chunk[j:],z[:])
  }
  hash,e:=s.casWrite(chunk);mustOK(t,e)
  d.Refs=append(d.Refs,repChunkRef{SHA:hash,Len:uint32(width)})
  data=append(data,chunk...)
 }
 d.Size=int64(len(data))
 if _,e:=s.PutObject("b",key,data,"x",nil);e!=nil{t.Fatal(e)}
 entry,m:=repManifestOf(t,s,"b",key)
 id:=sha256.Sum256(data)
 if m.ObjectSHA256!=fmt.Sprintf("%x",id){t.Fatal("manifest digest differs")}
 obj:=&repObject{Kind:repKindConcat,Size:d.Size,Members:[]repMember{{Role:repStored,SHA:id,Size:d.Size}}}
 wire,e:=obj.marshal();mustOK(t,e)
 rep,e:=s.casWrite(wire);mustOK(t,e)
 root:=&repRoot{ManifestUUID:entry.manifestUUID,ObjSHA:id,ObjSize:d.Size,Rep:rep,Descs:map[[32]byte]*repDesc{id:d}}
 mustOK(t,s.publishRepRoot(root))
 return ma1136Case{key,entry.manifestUUID,data,n}
}

func TestMA1136SignedSparseDescriptors(t *testing.T){
 useLooseLayout(t,"actual virtual descriptor root route")
 l:=newAuthLab(t);defer l.close()
 l.s.setRepMode(repModePrefer)
 bank:=[]ma1136Case{ma1136Publish(t,l.s,48,25),ma1136Publish(t,l.s,128,44),ma1136Publish(t,l.s,640,131)}
 l.reclaim()
 l.s.setRepMode(repModePrefer)
 probe:=l.s.newRepSource(nil,nil)
 packs:=len(probe.snapshot().packs);probe.close()
 if packs==0{t.Fatal("fixture lost packed route")}
 read:=gf2SignedReader(t,l)
 before:=l.s.rep.fallbacks.Load()
 c:=l.s.repCache()
 var sizes [3]int
 for i,x:=range bank{
  for j:=0;j<48;j++{
   width:=4096;if j%7==0{width=16384}
   a:=(j*39607+i*829)%(len(x.data)-width)
   if b:=read(x.key,a,width);!bytes.Equal(b,x.data[a:a+width]){t.Fatal("signed range changes",i,j)}
  }
  fi,e:=os.Stat(l.s.repRootPath(x.uuid));mustOK(t,e)
  c.mu.Lock();entry,ok:=c.roots[x.uuid]
  if !ok||entry.cost!=6*fi.Size()+512{c.mu.Unlock();t.Fatal("scope unexpectedly changes charge",i)}
  for _,d:=range entry.root.Descs{
   if x.n>=128{
    if len(d.rangeStarts)!=(x.n+31)/32||len(d.offs)!=0{c.mu.Unlock();t.Fatal("sparse guard changed",i)}
   }else if len(d.offs)!=x.n+1||len(d.rangeStarts)!=0{
    c.mu.Unlock();t.Fatal("dense guard changed",i)
   }
   sizes[i]+=8*(cap(d.offs)+cap(d.rangeStarts))
  }
  c.mu.Unlock()
 }
 if l.s.rep.fallbacks.Load()!=before{t.Fatal("signed ranges fell back")}
 l.verifyOK("sparse virtual offsets")
 t.Logf("signed=144 packs=%d dense48=%d sparse128=%d sparse640=%d",packs,sizes[0],sizes[1],sizes[2])
}
func TestMA1136OffsetBeyondFourGiB(t *testing.T){
 const n=16640
 d:=&repDesc{Size:int64(n)*repDirectMax,Refs:make([]repChunkRef,n)}
 for i:=range d.Refs{d.Refs[i].Len=repDirectMax}
 mustOK(t,d.validate())
 for _,off:=range []int64{0,1574893,1<<32-19,1<<32,1<<32+17,d.Size-1}{
  j,pos:=d.seekOffset(off)
  if j!=int(off/repDirectMax)||pos!=off-off%repDirectMax{t.Fatal("wrong offset above 32 bits",off,j,pos)}
 }
}

func TestMA1136ProducerCacheTransition(t *testing.T){
 l:=df24Lab(t)
 want:=df24Sig(df24Graph(t,l.s,df24NoCache(OptimizePolicy{})))
 current:=rgProducerSums
 defer func(){rgProducerSums=current}()
 old:=maps.Clone(current)
 old['C']="1335fb93cf22023153d44de8278f943b99482e704019c974968c2ef053f3f4cc"
 old['O']="8e66bc57519eeb77d32de34a1746395067745f5770dcced119b8572008b60f4e"
 old['P']=old['O']
 rgProducerSums=old
 seed:=df24Graph(t,l.s,OptimizePolicy{})
 if df24Sig(seed)!=want||seed.pc.st.OptionMisses==0{t.Fatal("old namespace did not seed expected graph",seed.pc.st)}
 rgProducerSums=current
 cold:=df24Graph(t,l.s,OptimizePolicy{})
 if df24Sig(cold)!=want||cold.pc.st.OptionMisses==0||cold.pc.st.OptionHits!=0||cold.pc.st.ShortlistHits==0{t.Fatal("unexpected upgrade invalidation",cold.pc.st)}
 warm:=df24Graph(t,l.s,OptimizePolicy{})
 if df24Sig(warm)!=want||warm.pc.st.OptionMisses!=0||warm.pc.st.OptionHits==0{t.Fatal("new namespace does not warm",warm.pc.st)}
 t.Logf("upgrade_option_misses=%d upgrade_shortlist_hits=%d next_option_hits=%d identical_graph=true",cold.pc.st.OptionMisses,cold.pc.st.ShortlistHits,warm.pc.st.OptionHits)
}
