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
  return out
 }
 for _,local:=range []bool{false,true}{a,b:=run(true,local),run(false,local);if !reflect.DeepEqual(a,b){t.Fatal("legacy partial/local changed",local,a,b)}}
}
