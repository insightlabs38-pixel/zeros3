package main
import("bytes";"crypto/sha256";"encoding/hex";"fmt";"os";"path/filepath";"slices";"testing")
func TestBacklogNativeRepairProofCost2400(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"{t.Fatal("owner")}
 elf,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e);if fmt.Sprintf("%x",sha256.Sum256(elf))!="1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"{t.Fatal("source ELF")}
 store,e:=OpenStore(t.TempDir());must(e);defer store.Close()
 for _,rooted:=range []bool{true,false}{
  b,e:=store.newPackBuilderAs(tierCold,nil,128,rooted);must(e)
  for i:=range 128{src:=raw;if i%2==1{src=elf};n:=4096<<uint(i%6);at:=(i*117903)%(len(src)-n);p:=src[at:at+n];b.Add(sha256.Sum256(p),p)}
  path,_,e:=b.Finish();must(e);defer os.Remove(path);_,_,e=verifyPackFile(path);must(e);original,e:=os.ReadFile(path);must(e)
  en,sum,e:=readPackLayout(bytes.NewReader(original),int64(len(original)));must(e);id:=hex.EncodeToString(sum[:]);p:=newPackBodyProof(id,en);if p.rooted!=rooted{t.Fatal("actual pack kind",rooted,p.rooted)};p.Write(original[:len(original)-packFooterSize]);if !p.ok(){t.Fatal("original exact native proof")}
  dir:=t.TempDir();places:=&protPlaces{all:[]protPlace{{dir:filepath.Join(dir,"local"),local:true}}};must(os.MkdirAll(places.all[0].dir,0700));for i:=range 6{p:=filepath.Join(dir,fmt.Sprint(i));must(os.MkdirAll(filepath.Join(p,"tmp"),0700));places.all=append(places.all,protPlace{dir:p,group:fmt.Sprint(i)})}
  g:=protGeom{k:4,m:2,slice:protDefaultSlice,size:int64(len(original))};var st protEncodeStats;must(protEncodePack(path,id,g,false,places,nil,nil,&st,map[int]bool{}))
  sets,e:=scanProtSets(places);must(e);if len(sets[id])!=1{t.Fatal("actual set")}
  for _,lane:=range []string{"one","eight","header","index","footer"}{
   bad:=bytes.Clone(original);var offsets []int64
   switch lane{case "one":offsets=[]int64{int64(en[25].off)+731};case "eight":for i:=range 8{offsets=append(offsets,int64(en[11+i*11].off)+37)};case "header":offsets=[]int64{1};case "index":offsets=[]int64{int64(len(original)-packFooterSize-16)};case "footer":offsets=[]int64{int64(len(original)-1)}}
   for _,off:=range offsets{bad[off]^=1};scratch:=filepath.Join(t.TempDir(),"scratch.pack");must(os.WriteFile(scratch,bad,0600))
   r,e:=openProtSet(sets[id][0],places,scratch);must(e);f,e:=os.Open(scratch);must(e);v:=&protFixView{f:f,r:r,good:map[[2]int]bool{},fix:map[[2]int][]byte{}}
   es,sum,e:=readPackLayout(v,g.size);must(e);if sum!=[32]byte(sha256OfID2400(id)){t.Fatal("root proof id")}
   proof:=newPackBodyProof(id,es);buf:=make([]byte,1<<20);for off:=int64(0);off<g.size-packFooterSize;off+=int64(len(buf)){b:=buf[:min(int64(len(buf)),g.size-packFooterSize-off)];n,e:=v.ReadAt(b,off);must(e);if n!=len(b){t.Fatal("full view")};proof.Write(b)};if !proof.ok(){t.Fatal("exact full reconstructed proof")}
   var ranges [][2]int64;var fixBytes int64;for at,p:=range v.fix{lo,hi:=g.span(at[0],at[1]);off:=int64(at[0])*g.colLen()+lo;fixBytes+=int64(len(p));if !bytes.Equal(p,original[off:off+hi-lo]){t.Fatal("exact reconstructed slice")};ranges=append(ranges,[2]int64{off,off+hi-lo})}
   slices.SortFunc(ranges,func(a,b [2]int64)int{if a[0]<b[0]{return -1};if a[0]>b[0]{return 1};return 0})
   affected:=0;var payload int64
   for _,x:=range es{a,z:=int64(x.off)-x.recHdr(),int64(x.off)+int64(x.stored);hit:=false;for _,y:=range ranges{if a<y[1]&&y[0]<z{hit=true;break}};if !hit{continue};affected++;payload+=int64(x.stored);p:=make([]byte,z-a);n,e:=v.ReadAt(p,a);must(e);if n!=len(p)||!packRecordHeaderOK(p,x)||!bytes.Equal(p,original[a:z]){t.Fatal("affected record exact bytes")};if rooted&&sha256.Sum256(p[x.recHdr():])!=x.sha{t.Fatal("affected rooted digest")}}
   must(f.Close());r.close()
   // Full stock repair still owns the only write authority.
   r,e=openProtSet(sets[id][0],places,scratch);must(e);n,wr,e:=protMendInPlace(r,scratch,func()(func(),error){return func(){},nil});must(e);r.close();actual,e:=os.ReadFile(scratch);must(e);if !bytes.Equal(actual,original)||n!=len(ranges)||wr!=fixBytes{t.Fatal("actual full repair",lane,n,wr)}
   t.Logf("rooted=%t lane=%s pack_bytes=%d records=%d fixed_slices=%d fixed_bytes=%d affected_records=%d conditional_payload_bytes=%d full_body_bytes=%d",rooted,lane,len(original),len(es),n,wr,affected,payload,len(original)-packFooterSize)
  }
 }
}
func sha256OfID2400(id string)(a [32]byte){b,e:=hex.DecodeString(id);if e!=nil||len(b)!=32{panic("fixture digest")};copy(a[:],b);return}
