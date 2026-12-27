package main
import(
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "testing"
 "time"
)
type compiledRow2324 struct{SHA [32]byte;Data []byte}
type compiledCache2324 struct{Basis,Target [32]byte;BaseUUID,TargetUUID,Mode string;Root []byte;Kind repKind;Records []compiledRow2324}
func TestBacklogCompiledRestartReference2324(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("source"));must(s.KeepVersions("source"))
 gzipBytes:=func(p []byte,level int)[]byte{var b bytes.Buffer;w,e:=gzip.NewWriterLevel(&b,level);must(e);_,e=w.Write(p);must(e);must(w.Close());return b.Bytes()}
 type pair struct{base,target []byte;mode string}
 var jobs []pair
 for i:=0;i<3;i++{p:=bytes.Clone(raw[i*117903:i*117903+(128<<10)]);q:=bytes.Clone(p);for at:=i*91;at<len(q);at+=4096{q[at]^=1}
  jobs=append(jobs,pair{p,q,"bitpatch"})
  a,b:=gzipBytes(p,1),gzipBytes(q,6)
  jobs=append(jobs,pair{a,b,"distance-corrected"},pair{a,b,"relative"})
 }
 type saved struct{b,t manifestV1;pair pair;path string;frames []compiledAuthFrame;kind repKind;full int64}
 var entries []saved
 put:=func(k string,b []byte)manifestV1{en,e:=s.PutObject("source",k,b,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);return m}
 // One real prepared candidate per local checkpoint. No production cache writes.
 for i,x:=range jobs{
  bm:=put(fmt.Sprintf("base-%d",i),x.base);tm:=put(fmt.Sprintf("target-%d",i),x.target)
  start:=time.Now();c,e:=prepareCompiledAuthority(t.Context(),bm,tm,x.base,x.target,x.mode);elapsed:=time.Since(start)
  if e!=nil{t.Logf("real input job=%d mode=%s declined=%v",i,x.mode,e);continue}
  rb,e:=c.root.marshal();must(e)
  rec:=compiledCache2324{Basis:c.basis,Target:sha256.Sum256(x.target),BaseUUID:bm.ManifestUUID,TargetUUID:tm.ManifestUUID,Mode:x.mode,Root:rb,Kind:c.kind}
  baseIDs:=map[[32]byte]int64{};for _,p:=range bm.Chunks{h,e:=decodeHexSHA256(p.SHA256);must(e);baseIDs[h]=p.Length}
  var full,omitted int64
  for _,h:=range sortedSHAKeys(c.records){b:=c.records[h];full+=int64(len(b));if n,ok:=baseIDs[h];ok&&n==int64(len(b)){v,e:=s.casRead(h);must(e);if !bytes.Equal(v,b){t.Fatal("base component exact")};omitted+=int64(len(b));continue};rec.Records=append(rec.Records,compiledRow2324{h,b})}
  encoded,e:=json.Marshal(rec);must(e);path:=filepath.Join(t.TempDir(),"candidate.json");must(writeFileDurable(filepath.Dir(path),path,encoded))
  entries=append(entries,saved{bm,tm,x,path,c.frames,c.kind,full})
  t.Logf("actual job=%d mode=%s fresh_compile=%s full_record_bytes=%d source_bytes_omitted=%d restart_frame_bytes=%d owned_records=%d",i,x.mode,elapsed,full,omitted,len(encoded),len(rec.Records))
 }
 if len(entries)<3{t.Fatal("actual compiled candidates insufficient",len(entries))}
 must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
 for i,x:=range entries{
  start:=time.Now();b,e:=os.ReadFile(x.path);must(e);var rec compiledCache2324;must(json.Unmarshal(b,&rec))
  if rec.BaseUUID!=x.b.ManifestUUID||rec.TargetUUID!=x.t.ManifestUUID||rec.Basis!=sha256.Sum256(x.pair.base)||rec.Target!=sha256.Sum256(x.pair.target)||rec.Mode!=x.pair.mode||rec.Kind!=x.kind{t.Fatal("exact source and mode identity")}
  actual,e:=unmarshalRepRoot(rec.Root);must(e);if actual.ManifestUUID!=rec.TargetUUID||actual.ObjSHA!=rec.Target||actual.ObjSize!=int64(len(x.pair.target)){t.Fatal("exact root bind")}
  components:=map[[32]byte][]byte{};for _,p:=range x.b.Chunks{h,e:=decodeHexSHA256(p.SHA256);must(e);v,e:=s.casRead(h);must(e);if int64(len(v))!=p.Length||sha256.Sum256(v)!=h{t.Fatal("base piece proof")};components[h]=v}
  for _,r:=range rec.Records{if sha256.Sum256(r.Data)!=r.SHA||components[r.SHA]!=nil{t.Fatal("record ownership/digest")};components[r.SHA]=r.Data}
  rep,e:=unmarshalRep(components[actual.Rep],repProdLimits);must(e)
  frames,e:=profileCompiledAuthority(t.Context(),rep,func(id [32]byte)([]byte,error){v,ok:=components[id];if !ok{return nil,errRepMismatch};return v,nil});must(e);if !reflect.DeepEqual(frames,x.frames){t.Fatal("exact replay geometry/cost changed")}
  src:=s.newRepSource(actual.Descs,nil);src.mem=components;env:=&repEnv{Src:src,Limits:repProdLimits};n,h,e:=env.reconstruct(actual.Rep,io.Discard);must(e);src.close();if n!=actual.ObjSize||h!=rec.Target{t.Fatal("complete native reconstructed target mismatch")}
  restart:=time.Since(start)
  // Ordinary existing native staging proof uses exact reconstructed components
  // and no authority publication. This remains disposable research state.
  c:=&compiledAuthCandidate{root:actual,basis:rec.Basis,records:components,frames:frames,kind:rec.Kind}
  must(s.stageCompiledAuthority(t.Context(),c,0))
  native:=s.newRepSource(actual.Descs,nil);ne:=&repEnv{Src:native,Limits:repProdLimits};n,h,e=ne.reconstruct(actual.Rep,io.Discard);must(e);native.close();if n!=actual.ObjSize||h!=rec.Target{t.Fatal("native physical reconstructed target")}
  t.Logf("actual cache_restart=%d mode=%s record_bytes=%d frame=%d replay_and_full_proof=%s frames=%d",i,rec.Mode,x.full,len(b),restart,len(frames))
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
