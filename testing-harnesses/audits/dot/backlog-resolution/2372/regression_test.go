package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "testing"
)
func TestBacklogNativeProtectedPartialAggregation2372(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 source,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 elf,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e)
 if fmt.Sprintf("%x",sha256.Sum256(source))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"||fmt.Sprintf("%x",sha256.Sum256(elf))!="1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"{t.Fatal("fixture identities")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,raw:=range [][]byte{source,elf}{
  b,e:=s.newPackBuilder(tierCold,nil,10);must(e)
  for i:=range 10{n:=65536+i*731;off:=i*172391%(len(raw)-n);p:=raw[off:off+n];b.Add(sha256.Sum256(p),p)}
  path,_,e:=b.Finish();must(e);_,_,e=verifyPackFile(path);must(e);body,e:=os.ReadFile(path);must(e)
  f,e:=os.Open(path);must(e);_,sum,e:=readPackLayout(f,int64(len(body)));must(e);must(f.Close());id:=hex.EncodeToString(sum[:])
  for _,km:=range [][2]int{{4,2},{6,3}}{
   g:=protGeom{k:km[0],m:km[1],slice:4096,size:int64(len(body))}
   dir:=t.TempDir();p:=&protPlaces{all:[]protPlace{{local:true,dir:filepath.Join(dir,"local")}}};must(os.MkdirAll(p.all[0].dir,0700))
   for i:=range g.k+g.m{d:=filepath.Join(dir,fmt.Sprint(i));must(os.MkdirAll(filepath.Join(d,"tmp"),0700));p.all=append(p.all,protPlace{dir:d,group:fmt.Sprint(i/g.m)})}
   var st protEncodeStats;must(protEncodePack(path,id,g,false,p,nil,nil,&st,map[int]bool{}))
   sets,e:=scanProtSets(p);must(e);if len(sets[id])!=1{t.Fatal("actual set")};ps:=sets[id][0]
   groups:=map[int]string{};for _,f:=range ps.files{must(protFileSound(filepath.Join(p.all[f.place].dir,f.name),f));groups[f.first]=p.all[f.place].group}
   if len(groups)!=g.k+g.m{t.Fatal("column geometry")}
   for _,lostGroup:=range []string{"0","1","2"}{
    cut:=*ps;cut.files=nil;var lostData []int
    for _,f:=range ps.files{if groups[f.first]==lostGroup{if f.first<g.k{lostData=append(lostData,f.first)}}else{cut.files=append(cut.files,f)}}
    if len(lostData)==0{continue};slices.Sort(lostData)
    for _,all:=range []bool{false,true}{
     need:=lostData[:1];if all{need=lostData}
     stock,e:=openProtSet(&cut,p,"");must(e);rd,e:=openProtSet(&cut,p,"");must(e)
     var modeled,sourceBytes int64;var groupsUsed,targets,rows int;reconstructed:=make([]byte,len(body))
     for row:=0;row<g.slices(0);row++{
      var wanted []int
      for _,j:=range need{if lo,hi:=g.span(j,row);lo!=hi{wanted=append(wanted,j)}}
      if len(wanted)==0{continue}
      prior:=rd.read;var use []int;var got [][]byte
      for j:=0;j<g.k+g.m&&len(use)<g.k;j++{lo,hi:=g.span(j,row);if lo==hi{use=append(use,j);got=append(got,nil);continue}
       if groups[j]==lostGroup{continue};b:=rd.slice(j,row);if b!=nil{use=append(use,j);got=append(got,b)}}
      if len(use)!=g.k{t.Fatal("actual k helper proof")}
      sourceBytes+=rd.read-prior
      inv,e:=protDecoder(g.k,use);must(e)
      expected,e:=stock.row(row,wanted);must(e)
      rows++
      for _,j:=range wanted{lo,hi:=g.span(0,row);partial:=map[string][]byte{}
       for t,col:=range use{if len(got[t])==0||inv[j][t]==0{continue};name:=groups[col];b:=partial[name];if b==nil{b=make([]byte,hi-lo);partial[name]=b};protMulAdd(b,got[t],inv[j][t])}
       v:=make([]byte,hi-lo);for _,b:=range partial{protMulAdd(v,b,1);modeled+=int64(len(b));groupsUsed++}
       a,z:=g.span(j,row);v=v[:z-a];off:=int64(j)*g.colLen()+a
       if !bytes.Equal(v,expected[j])||!bytes.Equal(v,body[off:off+int64(len(v))]){t.Fatal("actual aggregate proof")}
       copy(reconstructed[off:],v);targets++
      }
     }
     if sourceBytes!=stock.read{t.Fatal("actual shared helper cost",sourceBytes,stock.read)}
     // Full pack reconstruction in all-target panel: remaining healthy columns from independently verified native read.
     if all{for j:=0;j<g.k;j++{if slices.Contains(lostData,j){continue};for row:=0;row<g.slices(j);row++{b:=rd.slice(j,row);lo,_:=g.span(j,row);if b==nil{t.Fatal("actual healthy column")};copy(reconstructed[int64(j)*g.colLen()+lo:],b)}}
      if !bytes.Equal(reconstructed,body){t.Fatal("exact entire pack")}
      pfile:=filepath.Join(t.TempDir(),"recovered.pack");must(os.WriteFile(pfile,reconstructed,0600));_,_,e=verifyPackFile(pfile);must(e)
     }
     rd.close();stock.close()
     t.Logf("pack=%s k=%d m=%d lost_group=%s all_targets=%v lost_data=%d rows=%d targets=%d source_helper_bytes=%d modeled_receiver_aggregates=%d partial_groups=%d full_pack=%v",id[:12],g.k,g.m,lostGroup,all,len(lostData),rows,targets,sourceBytes,modeled,groupsUsed,all)
    }
   }
  }
  must(os.Remove(path))
 }
}
