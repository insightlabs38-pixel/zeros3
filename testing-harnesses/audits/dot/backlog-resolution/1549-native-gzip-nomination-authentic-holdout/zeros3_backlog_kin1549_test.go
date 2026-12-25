package main

import("bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"math";"math/rand/v2";"os";"path/filepath";"slices";"sort";"testing";"time")
type kcase1549 struct{name,family string;raw,logical []byte;man manifestV1;rawK,logicalK kinSketch;rawA,logicalA,tokenA []uint64}
type kmem1549 map[[32]byte][]byte
func (m kmem1549)Size(id [32]byte)(int64,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return int64(len(b)),nil}
func (m kmem1549)ReadAt(id [32]byte,p []byte,off int64)(int,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return bytes.NewReader(b).ReadAt(p,off)}
func score1549(a,b kinSketch)int64{var score int64;j:=newKinJoin([]kinSketch{a});j.cover(b,func(_ int32,n int64){score=n});return score}
func sketchVotes1549(a,b []uint64)int64{n:=int64(0);for _,v:=range a{if slices.Contains(b,v){n++}};return n}
func price1549(t *testing.T,s *Store,b,a kcase1549,mode string) int64 {
 st:=time.Now();c,e:=prepareCompiledAuthority(t.Context(),b.man,a.man,b.raw,a.raw,mode);if e!=nil{if e==errRepMismatch{t.Fatal(e)};t.Logf("compile1549 target=%s basis=%s mode=%s refused=%v ns=%d",a.name,b.name,mode,e,time.Since(st).Nanoseconds());return math.MaxInt64}
 env:=repEnv{Src:kmem1549(c.records),Limits:repProdLimits};var out bytes.Buffer;n,h,e:=env.reconstruct(c.root.Rep,&out);if e!=nil||n!=int64(len(a.raw))||h!=sha256.Sum256(a.raw)||!bytes.Equal(out.Bytes(),a.raw){t.Fatal("native complete translated proof",e)}
 base:=map[[32]byte]bool{};for _,r:=range b.man.Chunks{id,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};base[id]=true}
 var comp,logical,rawPrice int64;for id,p:=range c.records{if !base[id]{logical+=int64(len(p));comp+=int64(packPriceLen(p)+packRecordBytes)}}
 off:=0;for _,r:=range a.man.Chunks{end:=off+int(r.Length);rawPrice+=int64(packPriceLen(a.raw[off:end])+packRecordBytes);off=end}
 if off!=len(a.raw){t.Fatal("manifest length")}
 t.Logf("compile1549 target=%s basis=%s family_same=%t mode=%s exact=%t target_raw=%d native_target_estimate=%d extra_recipe_logical=%d extra_recipe_estimate=%d frames=%d ns=%d",a.name,b.name,a.family==b.family,mode,true,len(a.raw),rawPrice,logical,comp,len(c.frames),time.Since(st).Nanoseconds());return comp
}

func tokens1549(t *testing.T,raw []byte)[]uint64{
 _,s,e:=splitTranslationGzip(raw);if e!=nil{t.Fatal(e)}
 set:=map[uint64]bool{};for _,b:=range s.Blocks{for i:=0;i+4<=len(b.Tokens);i+=4{set[dwDcore_mix64(translateTokenKey(b.Tokens[i:],(1<<14)-1))]=true}}
 all:=make([]uint64,0,len(set));for v:=range set{all=append(all,v)};slices.Sort(all);return all[:min(128,len(all))]
}
func TestBacklogKinNormalized1549(t *testing.T){

 var rows []kcase1549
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
 for _,r:=range inventory{z,e:=os.ReadFile(filepath.Join("/usr/share",r.name));if e!=nil{t.Fatal(e)};if len(z)<kinMin||len(z)>1<<20{t.Fatal("fixture geometry",r.name,len(z))};g,e:=gzip.NewReader(bytes.NewReader(z));if e!=nil{t.Fatal(e)};p,e:=io.ReadAll(io.LimitReader(g,16<<20+1));g.Close();if e!=nil||len(p)>16<<20{t.Fatal("exact fixture",r.name,e)};rows=append(rows,kcase1549{name:r.name,family:r.family,raw:z,logical:p})}
 // Actual installed gzip assets, deterministic anonymized arrival order. Family labels are reporting-only.
 r:=rand.New(rand.NewPCG(1549,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 p:=rsDefaultParams();var rawNS,logicalNS,tokenNS int64;for i:=range rows{
 x:=&rows[i];key:=fmt.Sprintf("opaque/%03d.gz",i);if _,e=s.PutObject("b",key,x.raw,"",nil);e!=nil{t.Fatal(e)};_,x.man,e=s.HeadObject("b",key);if e!=nil{t.Fatal(e)}
 st:=time.Now();fs,l:=p.features(x.raw);sha:=sha256.Sum256(x.raw);x.rawK=newKinSketch(sha,fs,l);x.rawA=authFeatures(x.raw,16);rawNS+=time.Since(st).Nanoseconds()
 st=time.Now();g,e:=gzip.NewReader(bytes.NewReader(x.raw));if e!=nil{t.Fatal(e)};plain,e:=io.ReadAll(io.LimitReader(g,int64(len(x.logical))+1));g.Close();if e!=nil||!bytes.Equal(plain,x.logical){t.Fatal("exact logical fixture",e)};fs,l=p.features(plain);x.logicalK=newKinSketch(sha,fs,l);x.logicalA=authFeatures(plain,16);logicalNS+=time.Since(st).Nanoseconds();st=time.Now();x.tokenA=tokens1549(t,x.raw);tokenNS+=time.Since(st).Nanoseconds()
 t.Logf("row1549 id=%d name=%s family=%s raw=%d logical=%d raw_sha=%x logical_sha=%x",i,x.name,x.family,len(x.raw),len(x.logical),sha,sha256.Sum256(plain))
 }
 t.Logf("sketch1549 records=%d raw_ns=%d decompress_logical_ns=%d token_ns=%d",len(rows),rawNS,logicalNS,tokenNS)

 type candidate struct{i int;k,auth,tok int64;ratio float64}
 type agg struct{raw,chosen,calls,improved int64}
 stats:=map[string]*agg{};labels:=[]string{"temporal-raw","logical","logical-ratio","logical-token","oracle-positive"};for _,l:=range labels{stats[l]=&agg{}}
 for i,a:=range rows{
  if i==0{continue};var cand []candidate;for j,b:=range rows[:i]{cand=append(cand,candidate{j,score1549(a.logicalK,b.logicalK),sketchVotes1549(a.rawA,b.rawA),sketchVotes1549(a.tokenA,b.tokenA),math.Abs(math.Log(float64(len(a.raw))*float64(len(b.logical))/(float64(len(a.logical))*float64(len(b.raw)))))})}
  rank:=slices.Clone(cand);sort.SliceStable(rank,func(i,j int)bool{return rank[i].k>rank[j].k});if rank[0].k<=0{continue};best:=rank[0].k
  // Logical shortlist has only positive matches, secondary rank only within >= half best coverage.
  var shortlist []candidate;for _,x:=range rank{if x.k>=max(1,best/2){shortlist=append(shortlist,x)}}
  ratio:=slices.Clone(shortlist);sort.SliceStable(ratio,func(i,j int)bool{if ratio[i].ratio!=ratio[j].ratio{return ratio[i].ratio<ratio[j].ratio};return ratio[i].k>ratio[j].k})
  tok:=slices.Clone(shortlist);sort.SliceStable(tok,func(i,j int)bool{if tok[i].tok!=tok[j].tok{return tok[i].tok>tok[j].tok};return tok[i].k>tok[j].k})
  rawRank:=slices.Clone(cand);sort.SliceStable(rawRank,func(i,j int)bool{return rawRank[i].auth>rawRank[j].auth})
  pick:=func(x []candidate)[]int{var v []int;for _,y:=range x[:min(2,len(x))]{v=append(v,y.i)};return v}
  // Match native temporal first/latest two anchors; equal budget2 across all selectable strategies. Raw votes included only if an anchor duplicates.
  base:=[]int{0};if i>1{base=append(base,i-1)}else{for _,x:=range rawRank{if !slices.Contains(base,x.i)&&len(base)<2{base=append(base,x.i)}}}
  options:=map[string][]int{"temporal-raw":base,"logical":pick(shortlist),"logical-ratio":pick(ratio),"logical-token":pick(tok)}
  for _,x:=range cand{if x.k>0{options["oracle-positive"]=append(options["oracle-positive"],x.i)}}
  var rawPrice int64;off:=0;for _,r:=range a.man.Chunks{end:=off+int(r.Length);rawPrice+=packPriceLen(a.raw[off:end])+packRecordBytes;off=end}
  prices:=map[int]int64{};for _,l:=range labels{for _,j:=range options[l]{if _,ok:=prices[j];!ok{prices[j]=price1549(t,s,rows[j],a,"relative")}}}
  for _,l:=range labels{sel:=options[l];bestPrice:=rawPrice;winner:="raw";for _,j:=range sel{if prices[j]<bestPrice{bestPrice=prices[j];winner=rows[j].name}};st:=stats[l];st.raw+=rawPrice;st.chosen+=bestPrice;st.calls+=int64(len(sel));if bestPrice<rawPrice{st.improved++};t.Logf("choice1549 target=%s arm=%s count=%d winner=%s raw=%d chosen=%d",a.name,l,len(sel),winner,rawPrice,bestPrice)}
 }
 for _,l:=range labels{t.Logf("aggregate1549 arm=%s stats=%+v",l,*stats[l])}
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
}
