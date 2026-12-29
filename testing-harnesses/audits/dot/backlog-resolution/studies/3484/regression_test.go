package main
import("bytes";"context";"encoding/json";"fmt";"math/rand";"os";"path/filepath";"sync";"testing";"time")
func TestBacklogNativeVerityCache3484(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Data,Salt string;DataSize int64 `json:"data_size"`;DataBlock int64 `json:"data_block"`;HashBlock int64 `json:"hash_block"`;RootHash string `json:"root_hash"`;HashSize int64 `json:"hash_size"`}
 var refs struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3476/out/result.json");must(e);must(json.Unmarshal(b,&refs))
 var meta struct{Receipts []struct{File string;Selected []struct{NID uint64}}};b,e=os.ReadFile("/tmp/zs-resume/studies/3450/out/result.json");must(e);must(json.Unmarshal(b,&meta))
 base:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,m:=range refs.Rows{if m.Salt!="-"||m.Name!="compact"&&m.Name!="source"{continue};p:=filepath.Join(base,m.Data);source,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);opts:=VerityOptions{DataBlock:m.DataBlock,HashBlock:m.HashBlock,ExpectedRoot:m.RootHash};hash,e:=s.VolumeBuildVerity(context.Background(),source.Volume,source.Gen,opts);must(e)
  d,e:=s.VolumeOpenReader(source.Volume,source.Gen);must(e);defer d.Close();h,e:=s.VolumeOpenReader(hash.HashVolume,hash.HashGeneration);must(e);defer h.Close();stock,e:=OpenVerityView(d,d.Size(),h,h.Size(),opts);must(e);cached,e:=s.VolumeOpenVerity(source.Volume,source.Gen,hash.HashVolume,hash.HashGeneration,opts);must(e);defer cached.Close()
  var offsets []int64;if m.Name=="compact"{for _,r:=range meta.Receipts[0].Selected{offsets=append(offsets,int64(r.NID)*32)}};rnd:=rand.New(rand.NewSource(3484));for i:=0;i<128;i++{offsets=append(offsets,rnd.Int63n(m.DataSize-129))}
  f,e:=os.Open(p);must(e);defer f.Close();var samples [][]byte;for _,off:=range offsets{b:=make([]byte,129);_,e=f.ReadAt(b,off);must(e);samples=append(samples,b)}
  var stockTime,cacheTime time.Duration
  for repeat:=0;repeat<12;repeat++{for k:=0;k<2;k++{which:=(repeat+k)%2;v:=stock;if which==1{v=cached};start:=time.Now();for i,off:=range offsets{p:=make([]byte,129);_,e:=v.ReadAt(p,off);must(e);if !bytes.Equal(p,samples[i]){t.Fatal("exact selected authenticated bytes",off)}};if which==0{stockTime+=time.Since(start)}else{cacheTime+=time.Since(start)}}}
  a,z:=stock.Stats(),cached.Stats();if a.DataBlocks!=z.DataBlocks||a.VerifiedCacheHits!=0||z.VerifiedCacheHits==0||z.HashBlocks>a.HashBlocks/4||z.HashBlocks>m.HashSize/m.HashBlock{t.Fatal("actual cache proof counts",m.Name,a,z)}
  cached.cacheMu.Lock();used:=cached.cacheBytes;cached.cacheMu.Unlock();if used>verityCacheBudget{t.Fatal("cache bound",used)}
  var wg sync.WaitGroup;for j:=0;j<4;j++{wg.Add(1);go func(){defer wg.Done();for i,off:=range offsets{p:=make([]byte,129);if _,e:=cached.ReadAt(p,off);e!=nil||!bytes.Equal(p,samples[i]){t.Error("concurrent verified read",off,e)}}}()};wg.Wait()
  w,e:=s.VolumeOpenWriter(hash.HashVolume,hash.HashGeneration);must(e);defer w.Close();orig:=make([]byte,1);_,e=h.ReadAt(orig,0);must(e);orig[0]^=1;_,e=w.WriteAt(orig,0);must(e);bad,e:=w.Commit();must(e);wrong,e:=s.VolumeOpenVerity(source.Volume,source.Gen,bad.Volume,bad.Gen,opts);must(e);defer wrong.Close()
  if _,e=wrong.ReadAt(make([]byte,32),0);e==nil{t.Fatal("wrong hash tree accepted")};wrong.cacheMu.Lock();badLen:=len(wrong.cache);wrong.cacheMu.Unlock();if badLen!=0||wrong.Stats().VerifiedCacheHits!=0{t.Fatal("unverified proof seeded cache")}
  other:=opts;other.ExpectedRoot=fmt.Sprintf("%064x",uint64(0));rootWrong,e:=s.VolumeOpenVerity(source.Volume,source.Gen,hash.HashVolume,hash.HashGeneration,other);must(e);defer rootWrong.Close();if _,e=rootWrong.ReadAt(make([]byte,32),0);e==nil{t.Fatal("wrong explicit root accepted")}
  t.Logf("actual %s paired selected data blocks=%d hash reads stock=%d cached=%d cache bytes=%d stock wall=%s cached wall=%s",m.Name,a.DataBlocks,a.HashBlocks,z.HashBlocks,used,stockTime,cacheTime)
 }
}
