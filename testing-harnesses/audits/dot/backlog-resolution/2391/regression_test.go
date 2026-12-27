package main
import("bytes";"context";"crypto/sha256";"fmt";"os";"runtime/pprof";"testing";"time")
func TestBacklogNativeRebaseProfile2391(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner source")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("focus"));must(s.KeepVersions("focus"));must(s.CreateBucket("others"))
 base:=bytes.Clone(raw[:1<<20]);target:=bytes.Clone(base);for i:=4096;i<len(target);i+=4096{target[i]^=1}
 put:=func(bucket,key string,p []byte)manifestV1{o,e:=s.PutObject(bucket,key,p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(o.manifestUUID,o.manifestSHA256);must(e);return m}
 put("focus","history",base);put("focus","history",target)
 _,e=s.AuthorityMigrate(AuthPolicy{Bucket:"focus",Prefix:"history",Apply:true,AllowDelta:true,MinSaving:.001,MinObject:32768,MaxDepth:1,MaxBases:1,Candidates:4,Workers:2,Order:"oldest"});must(e)
 anchor:=bytes.Clone(raw[2<<20:3<<20]);put("focus","history",anchor);keep:=1;pr,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"focus",Key:"history",KeepLast:&keep});must(e);must(s.ApplyHistoryPrune(&pr))
 for i:=range 128{at:=(i*97313)%(len(raw)-(128<<10));p:=bytes.Clone(raw[at:at+(128<<10)]);if i%8==0{copy(p[:64<<10],base[:64<<10])};p=append(p,[]byte(fmt.Sprintf("native profile row %d",i))...);m:=put("others",fmt.Sprintf("obj/%03d",i),p);must(s.authEnsurePin(&authObj{sha:sha256.Sum256(p),man:m}))}
 files,e:=s.authFiles();must(e);recordProof:=func() [32]byte{h:=sha256.New();for _,id:=range files{r,e:=s.authLoad(id);must(e);if r==nil{t.Fatal("record")};p,e:=r.marshal();must(e);h.Write(id[:]);h.Write(p)};return [32]byte(h.Sum(nil))};before:=recordProof()
 expected,e:=s.authorityRebase(context.Background(),"focus","history",false,0,0);must(e);if expected.Targets<=0||expected.FreedRecordBytes<=0{t.Fatal("native actual dry candidate",expected)};expected.Elapsed=0
 prof,e:=os.Create("/tmp/zs-resume/studies/2391/native-cpu.pprof");must(e);must(pprof.StartCPUProfile(prof))
 start:=time.Now();for i:=range 20{got,e:=s.authorityRebase(context.Background(),"focus","history",false,0,0);must(e);got.Elapsed=0;if got!=expected{t.Fatal("exact repeated plan",i,got,expected)}}
 elapsed:=time.Since(start);pprof.StopCPUProfile();must(prof.Close())
 if recordProof()!=before{t.Fatal("dry profile mutated records")}
 _,got,e:=s.GetObject("focus","history");must(e);if !bytes.Equal(got,anchor){t.Fatal("actual current")}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("actual owner records=%d repeated_plans=20 exact=%+v elapsed=%s record_sha=%x",len(files),expected,elapsed,before)
}
