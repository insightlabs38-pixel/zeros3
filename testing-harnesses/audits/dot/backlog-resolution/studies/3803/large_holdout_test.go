package main
import("bytes";"crypto/sha256";"fmt";"os";"path/filepath";"reflect";"testing")
func TestBacklogProtectionPlacementPartial3803(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e)
 b,e:=s.newPackBuilder(tierHot,nil,2);must(e);for i:=0;i<2;i++{v:=raw[i*32768:(i+1)*32768];b.Add(sha256.Sum256(v),v)}
 path,entries,e:=b.Finish();must(e);info,e:=s.publishPackExact(tierHot,path,entries,&b.sum);must(e);pack,e:=os.ReadFile(info.path);must(e)
 g:=protGeom{k:2,m:1,slice:protPage,size:info.size}
 type placement struct{Place int;Digest [32]byte}
 run:=func(stock,local bool)map[int]placement{
  root:=t.TempDir();p:=&protPlaces{all:[]protPlace{{dir:filepath.Join(root,"local"),local:true}}}
  for i:=0;i<7;i++{p.all=append(p.all,protPlace{dir:filepath.Join(root,fmt.Sprint(i)),group:fmt.Sprint(i)})}
  for _,d:=range p.all{must(os.MkdirAll(filepath.Join(d.dir,"tmp"),0755))}
  ps:=&protSet{id:info.id,k:g.k,m:g.m,slice:g.slice};var st protEncodeStats;touched:=map[int]bool{}
  if local{
   if stock{must(protEncodePackStock3803(info.path,info.id,g,true,p,ps,nil,&st,touched))}else{must(protEncodePack(info.path,info.id,g,true,p,ps,nil,&st,touched))}
  }else{
   // Build both initial complete sets using exact old stock before the
   // partial operation, so same retained columns and domain order.
   must(protEncodePackStock3803(info.path,info.id,g,false,p,ps,nil,&st,touched))
   sets,e:=scanProtSets(p);must(e);q:=sets[info.id][0];have:=q.columns(g,p)
   i,ok:=have[0];if !ok{t.Fatal("missing old data column")};v:=q.files[i]
   must(os.Remove(filepath.Join(p.all[v.place].dir,v.name)))
   sets,e=scanProtSets(p);must(e);ps=sets[info.id][0];have=ps.columns(g,p);if len(have)==0{t.Fatal("partial set")}
   if stock{must(protEncodePackStock3803(info.path,info.id,g,false,p,ps,have,&st,touched))}else{must(protEncodePack(info.path,info.id,g,false,p,ps,have,&st,touched))}
  }
  for i:=range touched{must(syncDir(p.all[i].dir))}
  sets,e:=scanProtSets(p);must(e);ps=sets[info.id][0];have:=ps.columns(g,p);out:=map[int]placement{}
  for j,i:=range have{f:=ps.files[i];name:=filepath.Join(p.all[f.place].dir,f.name);must(protFileSound(name,f));v,e:=os.ReadFile(name);must(e);out[j]=placement{f.place,sha256.Sum256(v)}}
  if !local{r,e:=openProtSet(ps,p,"");must(e);buf:=make([]byte,g.size);n,e:=r.ReadAt(buf,0);must(e);r.close();if n!=len(pack)||!bytes.Equal(pack,buf){t.Fatal("complete after fill")}}
  if len(out)==0{t.Fatal("empty placement comparison")}
  return out
 }
 for _,local:=range []bool{false,true}{a,b:=run(true,local),run(false,local);if !reflect.DeepEqual(a,b){t.Fatal("legacy partial/local changed",local,a,b)}}
}

// Independent held-out actual physical pack population and failure-domain
// geometries; no change to engine eligibility or old partial sets.
func TestBacklogProtectionPlacementHeldout3805(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 base:="/workspace/scratch/59970b1bf780"
 var bodies [][]byte
 for _,name:=range []string{base+"/zs-pq-wide-mixed3731/cols128-rg16-dict.parquet",base+"/zs-training3780-a/91-16/state.safetensors",base+"/zs-chain3789-a/cut15.sqlite",base+"/zs-dot.xdz0Ui/toolchain/go/bin/go"}{
  b,e:=os.ReadFile(name);must(e);if len(b)<128<<10{t.Fatal("held-out corpus size",name)};t.Logf("actual heldout source=%s bytes=%d sha=%x",filepath.Base(name),len(b),sha256.Sum256(b));bodies=append(bodies,b)
 }
 type item struct{info packInfo;raw []byte};var items []item
 for i:=0;i<48;i++{
  n:=1+i%4;p,e:=s.newPackBuilder(tierHot,nil,n);must(e)
  for j:=0;j<n;j++{b:=bodies[(i+j)%len(bodies)];size:=(16<<10)<<uint((i+j)%3);off:=(i*9973+j*31337)%(len(b)-size);v:=b[off:off+size];p.Add(sha256.Sum256(v),v)}
  q,entries,e:=p.Finish();must(e);info,e:=s.publishPackExact(tierHot,q,entries,&p.sum);must(e);raw,e:=os.ReadFile(info.path);must(e);items=append(items,item{info,raw})
 }
 for _,top:=range []struct{n,k,m,groupSize int}{{8,3,2,1},{16,4,2,2},{32,6,3,2}}{
  baseline:=map[string]map[int][32]byte{};tolerances:=map[string]int{};baseBytes:=int64(-1)
  for _,stock:=range []bool{true,false}{
   root:=t.TempDir();p:=&protPlaces{all:[]protPlace{{dir:filepath.Join(root,"local"),local:true}}}
   for i:=0;i<top.n;i++{p.all=append(p.all,protPlace{dir:filepath.Join(root,fmt.Sprint(i)),group:fmt.Sprint(i/top.groupSize)})}
   for _,x:=range p.all{must(os.MkdirAll(filepath.Join(x.dir,"tmp"),0755))}
   touched:=map[int]bool{};var st protEncodeStats
   for _,x:=range items{g:=protGeom{k:top.k,m:top.m,slice:protPage,size:x.info.size};ps:=&protSet{id:x.info.id,k:g.k,m:g.m,slice:g.slice}
    if stock{must(protEncodePackStock3803(x.info.path,x.info.id,g,false,p,ps,nil,&st,touched))}else{must(protEncodePack(x.info.path,x.info.id,g,false,p,ps,nil,&st,touched))}
   }
   for i:=range touched{must(syncDir(p.all[i].dir))}
   sets,e:=scanProtSets(p);must(e);if len(sets)!=len(items){t.Fatal("actual pack count",len(sets),len(items))}
   var recovered,read int64
   for _,x:=range items{g:=protGeom{k:top.k,m:top.m,slice:protPage,size:x.info.size};ps:=sets[x.info.id][0];have:=ps.columns(g,p);if !ps.complete(g,p,false){t.Fatal("complete set")}
    tol:=ps.spread(have,p);if stock{tolerances[x.info.id]=tol;baseline[x.info.id]=map[int][32]byte{}}else if tolerances[x.info.id]>tol{t.Fatal("heldout tolerance worsened")}
    groups:=map[string]bool{}
    for _,i:=range have{f:=ps.files[i];groups[p.all[f.place].group]=true;v,e:=os.ReadFile(filepath.Join(p.all[f.place].dir,f.name));must(e);h:=sha256.Sum256(v);if stock{baseline[x.info.id][f.first]=h}else if baseline[x.info.id][f.first]!=h{t.Fatal("heldout column identity")}}
    for group:=range groups{cp:=*ps;cp.files=nil;for _,f:=range ps.files{if p.all[f.place].group!=group{cp.files=append(cp.files,f)}};r,e:=openProtSet(&cp,p,"");must(e);v:=make([]byte,g.size);n,e:=r.ReadAt(v,0);must(e);if n!=len(v)||!bytes.Equal(v,x.raw){t.Fatal("heldout degraded exact")};read+=r.read;recovered+=int64(n);r.close()}
   }
   if stock{baseBytes=st.Written}else if baseBytes!=st.Written{t.Fatal("heldout physical encoded bytes")}
   t.Logf("actual heldout n=%d k=%d m=%d groupsize=%d stock=%t packs=%d bytes=%d recovered=%d logicalRead=%d",top.n,top.k,top.m,top.groupSize,stock,len(items),st.Written,recovered,read)
  }
 }
}
