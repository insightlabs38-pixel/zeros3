package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
)
var ma1134Mode atomic.Int64
func ma1135CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
type ma1135Case struct{key,uuid string;data []byte;n int}
func ma1135Publish(t *testing.T,s *Store,n,seed int)ma1135Case{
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
 return ma1135Case{key,entry.manifestUUID,data,n}
}
func TestMA1135SignedVariableVirtualOffsets(t *testing.T){
 useLooseLayout(t,"same manifest-backed representation route across offset layouts")
 l:=newAuthLab(t);defer l.close()
 l.s.setRepMode(repModePrefer)
 bank:=[]ma1135Case{ma1135Publish(t,l.s,48,25),ma1135Publish(t,l.s,128,44),ma1135Publish(t,l.s,640,131)}
 l.reclaim()
 l.s.setRepMode(repModePrefer)
 packed:=l.s.newRepSource(nil,nil)
 packs:=len(packed.snapshot().packs)
 packed.close()
 if packs==0{t.Fatal("not exercising native packed component reads")}
 t.Logf("native_packs=%d",packs)
 read:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 defer func(){cache.purge();ma1134Mode.Store(0)}()
 fallback:=l.s.rep.fallbacks.Load()
 for r,order:=range [][]int64{{0,8,16,32,0},{32,16,0,8,0},{0,16,8,32,0}}{
  for _,m:=range order{
   ma1134Mode.Store(m);cache.purge()
   for _,v:=range bank{
    if p:=read(v.key,123,4096);!bytes.Equal(p,v.data[123:4219]){t.Fatal("warm range differs")}
   }
   runtime.GC()
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);cc:=ma1135CPU()
   for j:=0;j<144;j++{
    x:=bank[j%len(bank)]
    width:=4096
    if j%7==0{width=16384}
    pos:=(j*39607+r*829)%(len(x.data)-width)
    if p:=read(x.key,pos,width);!bytes.Equal(p,x.data[pos:pos+width]){t.Fatal("signed offset changes data",r,m,j)}
   }
   cpu:=ma1135CPU()-cc;runtime.ReadMemStats(&b)
   var table [3]int
   cache.mu.Lock()
   for i,v:=range bank{
    e,ok:=cache.roots[v.uuid]
    if !ok{cache.mu.Unlock();t.Fatal("root path not occupied",r,m,i)}
    for _,d:=range e.root.Descs{
     if m==0||v.n<64{
      if len(d.offs)!=v.n+1||len(d.ma1134Points)!=0{cache.mu.Unlock();t.Fatal("small/dense guard changed",v.n,m)}
     }else{
      if len(d.offs)!=0||d.ma1134Stride!=int(m)||len(d.ma1134Points)!=(v.n+int(m)-1)/int(m){cache.mu.Unlock();t.Fatal("sparse layout not used",v.n,m)}
     }
     table[i]+=8*(cap(d.offs)+cap(d.ma1134Points))
    }
   }
   cache.mu.Unlock()
   if l.s.rep.fallbacks.Load()!=fallback{t.Fatal("request fell back")}
   t.Logf("round=%d stride=%d signed=144 small_table=%d medium_table=%d wide_table=%d cpu=%d alloc=%d",r,m,table[0],table[1],table[2],cpu,b.TotalAlloc-a.TotalAlloc)
  }
 }
 l.verifyOK("signed sparse metadata geometry")
}
