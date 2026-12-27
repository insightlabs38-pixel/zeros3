package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "slices"
 "maps"
 "testing"
 "time"
)
type protLoad2371 struct{up,down []int64;ur,dr []float64}
func (b *protLoad2371) price(from,to int,n int64)float64{
 var top float64
 for i:=1;i<len(b.up);i++{u,d:=b.up[i],b.down[i];if i==from{u+=n};if i==to{d+=n};top=max(top,float64(u)/b.ur[i],float64(d)/b.dr[i])}
 return top
}
func (b *protLoad2371) note(from,to int,n int64){b.up[from]+=n;b.down[to]+=n}
func respreadModel2371(ps *protSet,g protGeom,p *protPlaces,want int,b *protLoad2371)(int64,error){
 have:=ps.columns(g,p);busy:=map[int]bool{};for _,f:=range ps.files{busy[f.place]=true}
 var moved int64
 for len(have)>0&&ps.spread(have,p)<want{
  loads:=map[string]int{};for _,i:=range have{loads[p.all[ps.files[i].place].group]++}
  maxFrom,minTo:=0,math.MaxInt
  for _,i:=range have{maxFrom=max(maxFrom,loads[p.all[ps.files[i].place].group])}
  for i,d:=range p.all{if !d.local&&!busy[i]{minTo=min(minTo,loads[d.group])}}
  from,at:=-1,-1;score:=math.Inf(1)
  for _,j:=range slices.Sorted(maps.Keys(have)){f:=ps.files[have[j]];if loads[p.all[f.place].group]!=maxFrom{continue}
   for i,d:=range p.all{if d.local||busy[i]||loads[d.group]!=minTo||d.group==p.all[f.place].group{continue}
    if s:=b.price(f.place,i,f.size);s<score{from,at,score=j,i,s}
   }
  }
  if from<0||at<0{return moved,fmt.Errorf("no legal improving placement")}
  f:=ps.files[have[from]];old,dir:=filepath.Join(p.all[f.place].dir,f.name),p.all[at].dir
  n,e:=protCopyFile(old,filepath.Join(dir,"tmp"),filepath.Join(dir,f.name),func(staged string)error{return protFileSound(staged,f)});if e!=nil{return moved,e}
  if e=os.Remove(old);e!=nil{return moved,e};if e=syncDir(p.all[f.place].dir);e!=nil{return moved,e}
  b.note(f.place,at,n);busy[f.place],busy[at]=false,true;f.place=at;ps.files[have[from]],moved=f,moved+n
 }
 return moved,nil
}
func TestBacklogNativeProtectedPlacement2371(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 elf,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e)
 if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"||fmt.Sprintf("%x",sha256.Sum256(elf))!="1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"{t.Fatal("actual source identity")}
 store,e:=OpenStore(t.TempDir());must(e);defer store.Close()
 makePlaces:=func(unique bool)*protPlaces{dir:=t.TempDir();p:=&protPlaces{all:[]protPlace{{local:true,dir:filepath.Join(dir,"local")}}};must(os.MkdirAll(p.all[0].dir,0700));for i:=range 12{d:=filepath.Join(dir,fmt.Sprint(i));must(os.MkdirAll(filepath.Join(d,"tmp"),0700));group:=fmt.Sprint(i/3);if unique{group=fmt.Sprint(i)};p.all=append(p.all,protPlace{dir:d,group:group})};return p}
 original:=makePlaces(true);type packData struct{body []byte;g protGeom};packs:=map[string]packData{}
 for i:=range 24{
  b,e:=store.newPackBuilder(tierCold,nil,8);must(e)
  for j:=range 8{src:=raw;if (i+j)%2==1{src=elf};n:=8192+(i%5+1)*(4096+j*307);at:=(i*117903+j*78131)%(len(src)-n);p:=bytes.Clone(src[at:at+n]);b.Add(sha256.Sum256(p),p)}
  path,_,e:=b.Finish();must(e);_,_,e=verifyPackFile(path);must(e);body,e:=os.ReadFile(path);must(e);f,e:=os.Open(path);must(e);_,sum,e:=readPackLayout(f,int64(len(body)));must(e);must(f.Close());id:=hex.EncodeToString(sum[:]);if packs[id].body!=nil{t.Fatal("distinct source pack")}
  g:=protGeom{k:4,m:2,slice:protDefaultSlice,size:int64(len(body))};packs[id]=packData{body,g}
  var st protEncodeStats;must(protEncodePack(path,id,g,false,original,nil,nil,&st,map[int]bool{}));must(os.Remove(path))
 }
 old,e:=scanProtSets(original);must(e);if len(old)!=len(packs){t.Fatal("actual native sets")}
 // All initial native set file bytes and placements frozen; both experiments start from the same actual producer.
 for _,mode:=range []string{"equal","heterogeneous"}{
  var expectedMoves int64
  for arm:=0;arm<2;arm++{
   p:=makePlaces(false);cfg:=&protectConfig{K:4,M:2}
   for i,d:=range p.all[1:]{cfg.Domains=append(cfg.Domains,protDomainConf{ID:fmt.Sprint(i),Group:d.group})}
   for id,ss:=range old{if len(ss)!=1||len(ss[0].files)!=6{t.Fatal("six exact native columns",id)}
    for _,f:=range ss[0].files{src:=filepath.Join(original.all[f.place].dir,f.name);must(protFileSound(src,f));b,e:=os.ReadFile(src);must(e);must(os.WriteFile(filepath.Join(p.all[f.place].dir,f.name),b,0600))}
   }
   sets,e:=scanProtSets(p);must(e)
   load:=&protLoad2371{up:make([]int64,len(p.all)),down:make([]int64,len(p.all)),ur:make([]float64,len(p.all)),dr:make([]float64,len(p.all))}
   for i:=1;i<len(p.all);i++{load.ur[i],load.dr[i]=64<<20,64<<20;if mode=="heterogeneous"{load.ur[i]=float64((32+(i%4)*32)<<20);load.dr[i]=float64((24+((i*7)%5)*24)<<20)}}
   var moved int64;var affected int;start:=time.Now()
   for _,id:=range slices.Sorted(maps.Keys(sets)){
    ps:=sets[id][0];g:=packs[id].g;want:=cfg.tolerates(g);have:=ps.columns(g,p)
    if ps.spread(have,p)>=want{continue};affected++
    before:=map[int]protFile{};for col,i:=range have{before[col]=ps.files[i]}
    var n int64
    if arm==0{n,e=ps.respread(g,p,want)}else{n,e=respreadModel2371(ps,g,p,want,load)};must(e)
    var observed int64;for col,i:=range ps.columns(g,p){f:=ps.files[i];if f.place!=before[col].place{observed+=f.size;if arm==0{load.note(before[col].place,f.place,f.size)}}}
    if observed!=n||ps.spread(ps.columns(g,p),p)<want{t.Fatal("actual moved bytes or placement")}
    moved+=n
   }
   wall:=time.Since(start);if affected==0||moved<=0{t.Fatal("actual move panel")}
   if arm==0{expectedMoves=moved};t.Logf("mode=%s arm=%d actual_total_copied=%d stock_baseline=%d",mode,arm,moved,expectedMoves)
   again,e:=scanProtSets(p);must(e)
   for id,ss:=range again{ps:=ss[0];g:=packs[id].g
    if ps.spread(ps.columns(g,p),p)<cfg.tolerates(g)||!ps.complete(g,p,false){t.Fatal("target spread")}
    for _,f:=range ps.files{must(protFileSound(filepath.Join(p.all[f.place].dir,f.name),f))}
    for _,lost:=range []string{"0","1","2","3"}{q:=*ps;q.files=nil;for _,f:=range ps.files{if p.all[f.place].group!=lost{q.files=append(q.files,f)}};rd,e:=openProtSet(&q,p,"");must(e);b:=make([]byte,len(packs[id].body));n,e:=rd.ReadAt(b,0);must(e);rd.close();if n!=len(b)||!bytes.Equal(b,packs[id].body){t.Fatal("actual group reconstruction")}}
   }
   t.Logf("mode=%s arm=%d actual_packs=%d affected=%d moved=%d up=%v down=%v modeled_peak_seconds=%.6f sequential_copy_wall=%s",mode,arm,len(packs),affected,moved,load.up[1:],load.down[1:],load.price(0,0,0),wall)
  }
 }
}
