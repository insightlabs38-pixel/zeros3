package main

import("bytes";"compress/gzip";"crypto/sha256";"debug/elf";"fmt";"io";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"sort";"testing";"time")
type kcase1546 struct{name,family string;raw,logical []byte;man manifestV1;rawK,logicalK kinSketch;rawA,logicalA []uint64}
type kmem1546 map[[32]byte][]byte
func (m kmem1546)Size(id [32]byte)(int64,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return int64(len(b)),nil}
func (m kmem1546)ReadAt(id [32]byte,p []byte,off int64)(int,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return bytes.NewReader(b).ReadAt(p,off)}
func gz1546(t *testing.T,p []byte,level int)[]byte{var z bytes.Buffer;g,e:=gzip.NewWriterLevel(&z,level);if e!=nil{t.Fatal(e)};if _,e=g.Write(p);e!=nil{t.Fatal(e)};if e=g.Close();e!=nil{t.Fatal(e)};return z.Bytes()}
func score1546(a,b kinSketch)int64{var score int64;j:=newKinJoin([]kinSketch{a});j.cover(b,func(_ int32,n int64){score=n});return score}
func sketchVotes1546(a,b []uint64)int64{n:=int64(0);for _,v:=range a{if slices.Contains(b,v){n++}};return n}
func price1546(t *testing.T,s *Store,b,a kcase1546,mode string){
 st:=time.Now();c,e:=prepareCompiledAuthority(t.Context(),b.man,a.man,b.raw,a.raw,mode);if e!=nil{if e==errRepMismatch{t.Fatal(e)};t.Logf("compile1546 target=%s basis=%s mode=%s refused=%v ns=%d",a.name,b.name,mode,e,time.Since(st).Nanoseconds());return}
 env:=repEnv{Src:kmem1546(c.records),Limits:repProdLimits};var out bytes.Buffer;n,h,e:=env.reconstruct(c.root.Rep,&out);if e!=nil||n!=int64(len(a.raw))||h!=sha256.Sum256(a.raw)||!bytes.Equal(out.Bytes(),a.raw){t.Fatal("native complete translated proof",e)}
 base:=map[[32]byte]bool{};for _,r:=range b.man.Chunks{id,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};base[id]=true}
 var comp,logical,rawPrice int64;for id,p:=range c.records{if !base[id]{logical+=int64(len(p));comp+=int64(packPriceLen(p)+packRecordBytes)}}
 off:=0;for _,r:=range a.man.Chunks{end:=off+int(r.Length);rawPrice+=int64(packPriceLen(a.raw[off:end])+packRecordBytes);off=end}
 if off!=len(a.raw){t.Fatal("manifest length")}
 t.Logf("compile1546 target=%s basis=%s family_same=%t mode=%s exact=%t target_raw=%d native_target_estimate=%d extra_recipe_logical=%d extra_recipe_estimate=%d frames=%d ns=%d",a.name,b.name,a.family==b.family,mode,true,len(a.raw),rawPrice,logical,comp,len(c.frames),time.Since(st).Nanoseconds())
}
func TestBacklogKinNormalized1546(t *testing.T){
 var rows []kcase1546
 add:=func(name,family string,p []byte){for _,l:=range []int{1,6}{z:=gz1546(t,p,l);if len(z)<kinMin{t.Fatal("short real compressed",name,len(z))};rows=append(rows,kcase1546{name:fmt.Sprintf("%s-l%d",name,l),family:family,raw:z,logical:p})}}
 for _,v:=range []int{179,183,187,191,195}{b,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",v));if e!=nil||len(b)<1<<20{t.Fatal("pinned source",v,e)};at:=(len(b)-(1<<20))/3;add(fmt.Sprintf("source-%d",v),"owner-source",b[at:at+(1<<20)])}
 root:=runtime.GOROOT();for _,name:=range []string{"go","gofmt","compile"}{p:=filepath.Join(root,"bin",name);if name=="compile"{p=filepath.Join(root,"pkg","tool","linux_amd64",name)};f,e:=elf.Open(p);if e!=nil{t.Fatal(e)};b,e:=f.Section(".text").Data();f.Close();if e!=nil||len(b)<512<<10{t.Fatal(e,len(b))};add(name,"elf-"+name,b[:512<<10])}
 // Real differing source/binary families, deterministic interleaving rather than chronology or filename clues.
 r:=rand.New(rand.NewPCG(1546,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 p:=rsDefaultParams();var rawNS,logicalNS int64;for i:=range rows{
 x:=&rows[i];key:=fmt.Sprintf("opaque/%03d.gz",i);if _,e=s.PutObject("b",key,x.raw,"",nil);e!=nil{t.Fatal(e)};_,x.man,e=s.HeadObject("b",key);if e!=nil{t.Fatal(e)}
 st:=time.Now();fs,l:=p.features(x.raw);sha:=sha256.Sum256(x.raw);x.rawK=newKinSketch(sha,fs,l);x.rawA=authFeatures(x.raw,16);rawNS+=time.Since(st).Nanoseconds()
 st=time.Now();g,e:=gzip.NewReader(bytes.NewReader(x.raw));if e!=nil{t.Fatal(e)};plain,e:=io.ReadAll(io.LimitReader(g,int64(len(x.logical))+1));g.Close();if e!=nil||!bytes.Equal(plain,x.logical){t.Fatal("exact logical fixture",e)};fs,l=p.features(plain);x.logicalK=newKinSketch(sha,fs,l);x.logicalA=authFeatures(plain,16);logicalNS+=time.Since(st).Nanoseconds()
 t.Logf("row1546 id=%d name=%s family=%s raw=%d logical=%d raw_sha=%x logical_sha=%x",i,x.name,x.family,len(x.raw),len(x.logical),sha,sha256.Sum256(plain))
 }
 t.Logf("sketch1546 records=%d raw_ns=%d decompress_logical_ns=%d",len(rows),rawNS,logicalNS)
 type candidate struct{i int;k,auth int64}
 var eligible,hitsRaw,hitsNorm,hitsRawAuth,hitsNormAuth,rawTop,normTop,priced int
 for i,a:=range rows{var raw,norm []candidate;related:=false;for j,b:=range rows[:i]{related=related||b.family==a.family;raw=append(raw,candidate{j,score1546(a.rawK,b.rawK),sketchVotes1546(a.rawA,b.rawA)});norm=append(norm,candidate{j,score1546(a.logicalK,b.logicalK),sketchVotes1546(a.logicalA,b.logicalA)})};if !related{continue};eligible++
 rank:=func(c []candidate,auth bool)[]candidate{v:=slices.Clone(c);sort.SliceStable(v,func(i,j int)bool{if auth{return v[i].auth>v[j].auth};return v[i].k>v[j].k});return v}
 hit:=func(c []candidate,auth bool,n int)bool{for _,v:=range c[:min(n,len(c))]{if rows[v.i].family==a.family&&((auth&&v.auth>0)||(!auth&&v.k>0)){return true}};return false}
 rk,nk,ra,na:=rank(raw,false),rank(norm,false),rank(raw,true),rank(norm,true)
 hRaw,hNorm:=hit(rk,false,4),hit(nk,false,4);if hRaw{hitsRaw++};if hNorm{hitsNorm++};if hit(ra,true,4){hitsRawAuth++};if hit(na,true,4){hitsNormAuth++};if hit(rk,false,1){rawTop++};if hit(nk,false,1){normTop++}
 t.Logf("rank1546 target=%s raw_top=%s:%d norm_top=%s:%d raw_hit4=%t norm_hit4=%t",a.name,rows[rk[0].i].name,rk[0].k,rows[nk[0].i].name,nk[0].k,hRaw,hNorm)
 // Only price first four genuine misses captured by normalized rank, never assume decompressed similarity equals compressed-output savings.
 if !hRaw&&hNorm&&priced<4&&rows[nk[0].i].family==a.family{b:=rows[nk[0].i];price1546(t,s,b,a,"relative");price1546(t,s,b,a,"distance-corrected");priced++}
 }
 t.Logf("summary1546 eligible=%d raw_kin_top1=%d logical_kin_top1=%d raw_kin_top4=%d logical_kin_top4=%d raw_auth_top4=%d logical_auth_top4=%d priced=%d",eligible,rawTop,normTop,hitsRaw,hitsNorm,hitsRawAuth,hitsNormAuth,priced)
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
}
