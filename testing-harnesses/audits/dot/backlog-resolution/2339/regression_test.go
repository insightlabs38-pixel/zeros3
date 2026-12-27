package main
import(
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "reflect"
 "testing"
 "time"
)
type pcRow2339 struct{SHA [32]byte;Data []byte}
type pcEntry2339 struct{Basis [32]byte;Kind repKind;Root []byte;Rows []pcRow2339}
type pcJob2339 struct{base,target []byte;bm,tm manifestV1;mode string;oracle *compiledAuthCandidate}
func TestBacklogNativeCompiledPacedCache2339(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("source"))
 gzipBytes:=func(p []byte,level int)[]byte{var b bytes.Buffer;w,e:=gzip.NewWriterLevel(&b,level);must(e);_,e=w.Write(p);must(e);must(w.Close());return b.Bytes()}
 var jobs []pcJob2339
 for i:=range 3{p:=bytes.Clone(raw[i*117903:i*117903+(128<<10)]);q:=bytes.Clone(p);for at:=i*91;at<len(q);at+=4096{q[at]^=1};a,b:=gzipBytes(p,1),gzipBytes(q,6)
  jobs=append(jobs,pcJob2339{base:p,target:q,mode:"bitpatch"},pcJob2339{base:a,target:b,mode:"distance-corrected"},pcJob2339{base:a,target:b,mode:"relative"})
 }
 put:=func(k string,b []byte)manifestV1{en,e:=s.PutObject("source",k,b,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);return m}
 for i:=range jobs{j:=&jobs[i];j.bm=put(fmt.Sprintf("base-%d",i),j.base);j.tm=put(fmt.Sprintf("target-%d",i),j.target);j.oracle,e=prepareCompiledAuthority(t.Context(),j.bm,j.tm,j.base,j.target,j.mode);must(e)}
 baseParts:=func(j *pcJob2339)map[[32]byte][]byte{out:=map[[32]byte][]byte{};off:=0;for _,c:=range j.bm.Chunks{if c.Length<=0||c.Length>int64(len(j.base)-off){t.Fatal("source geometry")};end:=off+int(c.Length);id,e:=decodeHexSHA256(c.SHA256);must(e);b:=j.base[off:end];if sha256.Sum256(b)!=id{t.Fatal("source piece")};out[id]=b;off=end};if off!=len(j.base){t.Fatal("source length")};return out}
 encode:=func(j *pcJob2339,c *compiledAuthCandidate)[]byte{r:=pcEntry2339{Basis:c.basis,Kind:c.kind};r.Root,e=c.root.marshal();must(e);base:=baseParts(j);for _,id:=range sortedSHAKeys(c.records){b:=c.records[id];if !bytes.Equal(base[id],b){r.Rows=append(r.Rows,pcRow2339{id,b})}};b,e:=json.Marshal(r);must(e);return b}
 decode:=func(j *pcJob2339,p []byte)*compiledAuthCandidate{var r pcEntry2339;must(json.Unmarshal(p,&r));root,e:=unmarshalRepRoot(r.Root);must(e)
  if root.ManifestUUID!=j.tm.ManifestUUID||root.ObjSHA!=sha256.Sum256(j.target)||root.ObjSize!=int64(len(j.target))||r.Basis!=sha256.Sum256(j.base){t.Fatal("candidate exact binding")}
  parts:=baseParts(j);for _,row:=range r.Rows{if sha256.Sum256(row.Data)!=row.SHA||parts[row.SHA]!=nil{t.Fatal("record proof")};parts[row.SHA]=row.Data}
  rep,e:=unmarshalRep(parts[root.Rep],repProdLimits);must(e);if rep.Kind!=r.Kind{t.Fatal("candidate kind")}
  frames,e:=profileCompiledAuthority(t.Context(),rep,func(id [32]byte)([]byte,error){b,ok:=parts[id];if !ok{return nil,errRepMismatch};return b,nil});must(e)
  native:=s.newRepSource(root.Descs,nil);native.mem=parts;env:=&repEnv{Src:native,Limits:repProdLimits};n,h,e:=env.reconstruct(root.Rep,io.Discard);must(e);native.close();if n!=root.ObjSize||h!=root.ObjSHA{t.Fatal("exact complete proof")}
  return &compiledAuthCandidate{root:root,basis:r.Basis,kind:r.Kind,frames:frames,records:parts}
 }
 must(s.Close());totalFresh:=0
 for pass:=0;pass<=len(jobs);pass++{
  s,e=OpenStore(dir);must(e);pol:=OptimizePolicy{CompiledTransforms:true,WorkBudget:1};g:=&rgGraph{pol:pol};m:=&authMigrator{};pc:=s.newPlanCache(pol);if pc==nil{t.Fatal("actual native cache disabled")}
  var hits,fresh,deferred,written int;var elapsed time.Duration
  for i:=range jobs{j:=&jobs[i];bm,e:=json.Marshal(j.bm);must(e);tm,e:=json.Marshal(j.tm);must(e);k:=pc.key('V',bm,tm,[]byte(j.mode));start:=time.Now();var c *compiledAuthCandidate
   if p:=pc.get('V',k);p!=nil{c=decode(j,p);hits++
   }else if g.spend(m,int64(len(j.base)+len(j.target))){c,e=prepareCompiledAuthority(t.Context(),j.bm,j.tm,j.base,j.target,j.mode);must(e);p:=encode(j,c);pc.put('V',k,p);fresh++;written+=len(p)
   }else{deferred++;continue}
   a,e:=c.root.marshal();must(e);b,e:=j.oracle.root.marshal();must(e);if !bytes.Equal(a,b)||c.kind!=j.oracle.kind||!reflect.DeepEqual(c.frames,j.oracle.frames)||!reflect.DeepEqual(c.records,j.oracle.records){t.Fatal("exact candidate",i,pass)}
   elapsed+=time.Since(start)
  }
  pc.finish(false);totalFresh+=fresh;t.Logf("pass=%d hits=%d fresh=%d deferred=%d work=%d raw_written=%d cache_alloc=%d cache_files=%d wall=%s",pass,hits,fresh,deferred,g.work,written,pc.st.Bytes,pc.st.Files,elapsed)
  if pass<len(jobs){if hits!=pass||fresh!=1||deferred!=len(jobs)-pass-1{t.Fatal("native bounded continuation",pass)}}else if hits!=len(jobs)||fresh!=0||deferred!=0||g.work!=0{t.Fatal("all hits after paced passes")}
  if pass==len(jobs){v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}}
  must(s.Close())
 }
 if totalFresh!=len(jobs){t.Fatal("exact one fresh compile per actual job")}
}
