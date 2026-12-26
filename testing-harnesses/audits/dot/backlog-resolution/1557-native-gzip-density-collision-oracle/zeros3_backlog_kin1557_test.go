package main

import("bytes";"compress/gzip";"crypto/sha256";"debug/elf";"fmt";"io";"math";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"sort";"testing";"time")
type kcase1557 struct{name,family string;raw,logical []byte;man manifestV1;rawK,logicalK kinSketch;rawA,logicalA,tokenA []uint64}
type kmem1557 map[[32]byte][]byte
func (m kmem1557)Size(id [32]byte)(int64,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return int64(len(b)),nil}
func (m kmem1557)ReadAt(id [32]byte,p []byte,off int64)(int,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return bytes.NewReader(b).ReadAt(p,off)}
func gz1557(t *testing.T,p []byte,level int)[]byte{var z bytes.Buffer;g,e:=gzip.NewWriterLevel(&z,level);if e!=nil{t.Fatal(e)};if _,e=g.Write(p);e!=nil{t.Fatal(e)};if e=g.Close();e!=nil{t.Fatal(e)};return z.Bytes()}
func score1557(a,b kinSketch)int64{var score int64;j:=newKinJoin([]kinSketch{a});j.cover(b,func(_ int32,n int64){score=n});return score}
func sketchVotes1557(a,b []uint64)int64{n:=int64(0);for _,v:=range a{if slices.Contains(b,v){n++}};return n}
func price1557(t *testing.T,s *Store,b,a kcase1557,mode string) int64 {
 st:=time.Now();c,e:=prepareCompiledAuthority(t.Context(),b.man,a.man,b.raw,a.raw,mode);if e!=nil{if e==errRepMismatch{t.Fatal(e)};t.Logf("compile1557 target=%s basis=%s mode=%s refused=%v ns=%d",a.name,b.name,mode,e,time.Since(st).Nanoseconds());return math.MaxInt64}
 env:=repEnv{Src:kmem1557(c.records),Limits:repProdLimits};var out bytes.Buffer;n,h,e:=env.reconstruct(c.root.Rep,&out);if e!=nil||n!=int64(len(a.raw))||h!=sha256.Sum256(a.raw)||!bytes.Equal(out.Bytes(),a.raw){t.Fatal("native complete translated proof",e)}
 base:=map[[32]byte]bool{};for _,r:=range b.man.Chunks{id,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};base[id]=true}
 var comp,logical,rawPrice int64;for id,p:=range c.records{if !base[id]{logical+=int64(len(p));comp+=int64(packPriceLen(p)+packRecordBytes)}}
 off:=0;for _,r:=range a.man.Chunks{end:=off+int(r.Length);rawPrice+=int64(packPriceLen(a.raw[off:end])+packRecordBytes);off=end}
 if off!=len(a.raw){t.Fatal("manifest length")}
 t.Logf("compile1557 target=%s basis=%s family_same=%t mode=%s exact=%t target_raw=%d native_target_estimate=%d extra_recipe_logical=%d extra_recipe_estimate=%d frames=%d ns=%d",a.name,b.name,a.family==b.family,mode,true,len(a.raw),rawPrice,logical,comp,len(c.frames),time.Since(st).Nanoseconds());return comp
}

func tokens1557(t *testing.T,raw []byte)[]uint64{
 _,s,e:=splitTranslationGzip(raw);if e!=nil{t.Fatal(e)}
 set:=map[uint64]bool{};for _,b:=range s.Blocks{for i:=0;i+4<=len(b.Tokens);i+=4{set[dwDcore_mix64(translateTokenKey(b.Tokens[i:],(1<<14)-1))]=true}}
 all:=make([]uint64,0,len(set));for v:=range set{all=append(all,v)};slices.Sort(all);return all[:min(128,len(all))]
}

func collision1557(t *testing.T)[]kcase1557{
 var rows []kcase1557
 add:=func(name,family string,p []byte){z:=gz1557(t,p,6);if len(z)<kinMin{t.Fatal("too small",name,len(z))};rows=append(rows,kcase1557{name:name,family:family,raw:z,logical:p})}
 for _,v:=range []int{179,183,187,191,195}{b,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",v));if e!=nil{t.Fatal(e)};for _,j:=range []int{1,2}{at:=(len(b)-(256<<10))*j/3;add(fmt.Sprintf("source-%d-%d",v,j),fmt.Sprintf("source-region-%d",j),b[at:at+(256<<10)])}}
 root:=runtime.GOROOT();for _,name:=range []string{"go","gofmt","compile"}{p:=filepath.Join(root,"bin",name);if name=="compile"{p=filepath.Join(root,"pkg","tool","linux_amd64",name)};f,e:=elf.Open(p);if e!=nil{t.Fatal(e)};b,e:=f.Section(".text").Data();f.Close();if e!=nil||len(b)<256<<10{t.Fatal("real text",e)};for _,j:=range []int{1,2}{at:=(len(b)-(256<<10))*j/3;add(fmt.Sprintf("%s-%d",name,j),name,b[at:at+(256<<10)])}}
 r:=rand.New(rand.NewPCG(1557,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]});return rows
}
func genuine1557(t *testing.T)[]kcase1557{

 var rows []kcase1557
 inventory:=[]struct{name,family string}{
 {"fonts/X11/encodings/large/big5.eten-0.enc.gz","big5"},
 {"fonts/X11/encodings/large/big5hkscs-0.enc.gz","big5"},
 {"fonts/X11/encodings/large/cns11643-2.enc.gz","font-cns"},
 {"fonts/X11/encodings/large/gb18030.2000-0.enc.gz","font-gb"},
 {"fonts/X11/encodings/large/gb2312.1980-0.enc.gz","font-gb"},
 {"fonts/X11/encodings/large/gbk-0.enc.gz","font-gb"},
 {"fonts/X11/encodings/large/jisx0208.1990-0.enc.gz","font-jis"},
 {"fonts/X11/encodings/large/ksc5601.1987-0.enc.gz","font-ksc"},
 {"javascript/jquery/jquery.min.map.gz","jquery"},
 {"javascript/leaflet/leaflet.esm.min.js.gz","leaflet"},
 {"javascript/leaflet/leaflet.min.js.gz","leaflet"},
 {"matplotlib/mpl-data/sample_data/s1045.ima.gz","dicom"},
 {"python3-plotly/datasets/gapminder.csv.gz","csv"},
 }
 for _,r:=range inventory{z,e:=os.ReadFile(filepath.Join("/usr/share",r.name));if e!=nil{t.Fatal(e)};if len(z)<kinMin||len(z)>1<<20{t.Fatal("fixture geometry",r.name,len(z))};g,e:=gzip.NewReader(bytes.NewReader(z));if e!=nil{t.Fatal(e)};p,e:=io.ReadAll(io.LimitReader(g,16<<20+1));g.Close();if e!=nil||len(p)>16<<20{t.Fatal("exact fixture",r.name,e)};rows=append(rows,kcase1557{name:r.name,family:r.family,raw:z,logical:p})}
 // Actual installed gzip assets, deterministic anonymized arrival order. Family labels are reporting-only.
 r:=rand.New(rand.NewPCG(1549,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
return rows
}
func panel1557(t *testing.T,cohort string,rows []kcase1557){
 t.Logf("cohort1557 name=%s rows=%d",cohort,len(rows))
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 p:=rsDefaultParams();var rawNS,logicalNS,tokenNS int64;for i:=range rows{
 x:=&rows[i];key:=fmt.Sprintf("opaque/%03d.gz",i);if _,e=s.PutObject("b",key,x.raw,"",nil);e!=nil{t.Fatal(e)};_,x.man,e=s.HeadObject("b",key);if e!=nil{t.Fatal(e)}
 st:=time.Now();fs,l:=p.features(x.raw);sha:=sha256.Sum256(x.raw);x.rawK=newKinSketch(sha,fs,l);x.rawA=authFeatures(x.raw,16);rawNS+=time.Since(st).Nanoseconds()
 st=time.Now();g,e:=gzip.NewReader(bytes.NewReader(x.raw));if e!=nil{t.Fatal(e)};plain,e:=io.ReadAll(io.LimitReader(g,int64(len(x.logical))+1));g.Close();if e!=nil||!bytes.Equal(plain,x.logical){t.Fatal("exact logical fixture",e)};fs,l=p.features(plain);x.logicalK=newKinSketch(sha,fs,l);x.logicalA=authFeatures(plain,16);logicalNS+=time.Since(st).Nanoseconds();st=time.Now();x.tokenA=tokens1557(t,x.raw);tokenNS+=time.Since(st).Nanoseconds()
 t.Logf("row1557 id=%d name=%s family=%s raw=%d logical=%d raw_sha=%x logical_sha=%x",i,x.name,x.family,len(x.raw),len(x.logical),sha,sha256.Sum256(plain))
 }
 t.Logf("sketch1557 records=%d raw_ns=%d decompress_logical_ns=%d token_ns=%d",len(rows),rawNS,logicalNS,tokenNS)


 type candidate struct{i int;k,auth,tok int64;ratio float64}
 type agg struct{raw,chosen,calls,improved int64}
 stats:=map[string]*agg{};var labels []string;for _,budget:=range []int{2,4,6}{for _,arm:=range []string{"native-temporal-raw","logical-ratio","token-only","diversified","density-only","signature-density"}{l:=fmt.Sprintf("%s-%d",arm,budget);labels=append(labels,l);stats[l]=&agg{}}};labels=append(labels,"oracle-all");stats["oracle-all"]=&agg{}
 for i,a:=range rows{
  if i==0{continue}
  recent:=map[uint64]int{};for j,b:=range rows[:i]{for _,v:=range b.rawA{recent[v]=j}}
  vote:=map[int]int64{};for _,v:=range a.rawA{if j,ok:=recent[v];ok{vote[j]++}}
  var cand []candidate;for j,b:=range rows[:i]{cand=append(cand,candidate{j,score1557(a.logicalK,b.logicalK),vote[j],sketchVotes1557(a.tokenA,b.tokenA),math.Abs(math.Log(float64(len(a.raw))*float64(len(b.logical))/(float64(len(a.logical))*float64(len(b.raw)))))})}
  logical:=slices.Clone(cand);sort.SliceStable(logical,func(i,j int)bool{return logical[i].k>logical[j].k})
  var shortlist []candidate;if logical[0].k>0{best:=logical[0].k;for _,x:=range logical{if x.k>=max(1,best/2){shortlist=append(shortlist,x)}}}
  ratio:=slices.Clone(shortlist);sort.SliceStable(ratio,func(i,j int)bool{if ratio[i].ratio!=ratio[j].ratio{return ratio[i].ratio<ratio[j].ratio};return ratio[i].k>ratio[j].k})
  tokens:=slices.Clone(cand);sort.SliceStable(tokens,func(i,j int)bool{if tokens[i].tok!=tokens[j].tok{return tokens[i].tok>tokens[j].tok};return tokens[i].ratio<tokens[j].ratio})
  density:=slices.Clone(cand);sort.SliceStable(density,func(i,j int)bool{return density[i].ratio<density[j].ratio})
  rawRank:=slices.Clone(cand);sort.SliceStable(rawRank,func(i,j int)bool{if rawRank[i].auth!=rawRank[j].auth{return rawRank[i].auth>rawRank[j].auth};return rawRank[i].i>rawRank[j].i})
  options:=map[string][]int{}
  add:=func(v []int,j,budget int)[]int{if len(v)<budget&&!slices.Contains(v,j){return append(v,j)};return v}
  for _,budget:=range []int{2,4,6}{
   raw:=[]int{0};raw=add(raw,i-1,budget)
   for _,x:=range rawRank{if i<=6||x.auth>0{raw=add(raw,x.i,budget)}}
   var rr,tt,div,dd,ee []int;for _,x:=range ratio{rr=add(rr,x.i,budget)}
   for _,x:=range tokens{if x.tok>0{tt=add(tt,x.i,budget)}};for _,x:=range density{dd=add(dd,x.i,budget);if sha256.Sum256(a.logical)==sha256.Sum256(rows[x.i].logical){ee=add(ee,x.i,budget)}};for _,x:=range density{ee=add(ee,x.i,budget)}
   for j:=0;j<max(len(rr),len(tt));j++{if j<len(rr){div=add(div,rr[j],budget)};if j<len(tt){div=add(div,tt[j],budget)}}
   // Backfill only when one ranking has too few positive candidates. Same exact native temporal/raw anchors, no family metadata.
   for _,x:=range raw{rr=add(rr,x,budget);tt=add(tt,x,budget);div=add(div,x,budget)}
   options[fmt.Sprintf("native-temporal-raw-%d",budget)]=raw
   options[fmt.Sprintf("logical-ratio-%d",budget)]=rr
   options[fmt.Sprintf("token-only-%d",budget)]=tt
   options[fmt.Sprintf("diversified-%d",budget)]=div;options[fmt.Sprintf("density-only-%d",budget)]=dd;options[fmt.Sprintf("signature-density-%d",budget)]=ee
  }
  for j:=0;j<i;j++{options["oracle-all"]=append(options["oracle-all"],j)}
  var rawPrice int64;off:=0;for _,r:=range a.man.Chunks{end:=off+int(r.Length);rawPrice+=packPriceLen(a.raw[off:end])+packRecordBytes;off=end}
  prices:=map[int]int64{};for _,j:=range options["oracle-all"]{prices[j]=price1557(t,s,rows[j],a,"relative")}
  for _,l:=range labels{sel:=options[l];bestPrice:=rawPrice;winner:="raw";for _,j:=range sel{if prices[j]<bestPrice{bestPrice=prices[j];winner=rows[j].name}};st:=stats[l];st.raw+=rawPrice;st.chosen+=bestPrice;st.calls+=int64(len(sel));if bestPrice<rawPrice{st.improved++};t.Logf("choice1557 target=%s arm=%s count=%d winner=%s raw=%d chosen=%d",a.name,l,len(sel),winner,rawPrice,bestPrice)}
 }
 for _,l:=range labels{t.Logf("aggregate1557 cohort=%s arm=%s stats=%+v",cohort,l,*stats[l])}
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
}

func TestBacklogKinDensity1557(t *testing.T){panel1557(t,"genuine",genuine1557(t));panel1557(t,"collision",collision1557(t))}
