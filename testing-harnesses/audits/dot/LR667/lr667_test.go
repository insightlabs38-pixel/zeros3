package main
import(
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "sort"
 "testing"
)
type lr667Program struct{
 file string
 lane,frame,id int
 start,end int64
 data []byte
 stored int
}
func TestLR667ColdFrameProgramGrouping(t *testing.T){
 for _,family:=range []string{"curl","nginx","zstd"}{
  paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),family+"-*.tar.gz"))
  if e!=nil||len(paths)!=4{t.Fatal("official corpus required")}
  var rr [4]map[string][]byte
  for i,p:=range paths{rr[i]=lr651Tar(t,p)}
  var names []string
  for name,newest:=range rr[3]{
   if len(newest)<16000||len(newest)>250000{continue}
   valid:=true
   for r:=1;r<4;r++{if len(rr[r-1][name])<4096||len(rr[r][name])<4096||bytes.Equal(rr[r-1][name],rr[r][name]){valid=false}}
   if valid{names=append(names,name)}
  }
  if len(names)<4{t.Fatal("four continuously evolving members required",family,len(names))}
  sort.Slice(names,func(i,j int)bool{
   a,b:=len(rr[3][names[i]]),len(rr[3][names[j]])
   if a!=b{return a>b};return names[i]<names[j]
  })
  ordered:=[]string{names[0],names[1],names[len(names)/3],names[len(names)/2]}
  var programs []lr667Program
  for r:=1;r<4;r++{
   for _,name:=range ordered{
    src,target:=[][]byte{rr[r-1][name]},rr[r][name]
    idx,e:=dwDcoreBuildIndex(src,dwDcoreDefaultParams());if e!=nil{t.Fatal(e)}
    o:=xdEncOpts{span:16<<10,program:12<<10,coding:true,resid:true,demote:true}
    b,refs,e:=xdEncodeOpsPol(df16Srcs(src),xdFromDw(idx.MatchLocal(target,32)),target,sha256.Sum256(target),o)
    if e!=nil{t.Fatal(e)}
    if len(refs)>1||len(refs)==1&&refs[0].SHA!=sha256.Sum256(src[0]){t.Fatal("base order")}
    restored,e:=df16EngineDecode(b,src[:len(refs)])
    if e!=nil||!bytes.Equal(restored,target){t.Fatal("native replay",e)}
    h,more,e:=xdParseHeader(b)
    if e!=nil||more||h.total!=int64(len(b)){t.Fatal("header",e)}
    for j,f:=range h.frames{
     p:=b[f.poff:f.poff+f.plen]
     stock:=len(p)
     if f.mode&xdModeDeflate!=0{p,e=xdInflateDict(p,nil,min(8*f.span+(64<<10),xdMaxProgram));if e!=nil{t.Fatal(e)}}
     programs=append(programs,lr667Program{name,r,j,len(programs),f.tpos,f.tpos+f.span,p,stock})
    }
   }
  }
  for _,cap:=range []int{32<<10,64<<10,128<<10}{
   for _,near:=range []bool{false,true}{
    seq:=append([]lr667Program(nil),programs...)
    if near{
     sort.SliceStable(seq,func(i,j int)bool{
      if seq[i].file!=seq[j].file{return seq[i].file<seq[j].file}
      if seq[i].frame!=seq[j].frame{return seq[i].frame<seq[j].frame}
      return seq[i].lane<seq[j].lane
     })
    }
    var raw []byte
    var set []lr667Program
    var costs []int
    single,total,groups,soloRead:=0,0,0,0
    type bucket struct {id, bytes int}
    where:=make([]bucket,len(programs))
    flush:=func(){
     if len(set)==0{return}
     z:=xdDeflate(raw,6)
     restored,e:=xdInflateDict(z,nil,int64(len(raw))+1)
     if e!=nil||!bytes.Equal(restored,raw){t.Fatal("group replay",e)}
     at,keep:=0,0
     for _,p:=range set{
      end:=at+len(p.data)
      if !bytes.Equal(restored[at:end],p.data){t.Fatal("program digest mismatch")}
      at=end;keep+=p.stored
     }
     size:=len(z)+8+12*len(set)
     // Unsupported/worse groups are left entirely as stock.
     if size<keep{
      total+=size
      for _,p:=range set{costs=append(costs,len(z));where[p.id]=bucket{-1-groups,len(z)}}
      groups++
     }else{
      total+=keep
      for _,p:=range set{costs=append(costs,p.stored);where[p.id]=bucket{p.id,p.stored}}
     }
     raw=raw[:0];set=set[:0]
    }
    for _,p:=range seq{
     if len(set)>=8||len(raw)+len(p.data)>cap{flush()}
     if len(p.data)>cap{total+=p.stored;costs=append(costs,p.stored);where[p.id]=bucket{p.id,p.stored}}else{raw=append(raw,p.data...);set=append(set,p)}
     single+=p.stored;soloRead+=p.stored
    }
    flush()
    sumRead:=0
    for _,n:=range costs{sumRead+=n}
    rangeStock,rangeGroup,numRanges:=0,0,0
    for r:=1;r<4;r++{
     for _,name:=range ordered{
      n:=int64(len(rr[r][name]))
      for j:=int64(0);j<16;j++{
       off:=j*(n-4096)/15
       seen:=map[int]bool{}
       for _,p:=range programs{
        if p.lane!=r||p.file!=name||p.end<=off||p.start>=off+4096{continue}
        rangeStock+=p.stored
        g:=where[p.id]
        if !seen[g.id]{rangeGroup+=g.bytes;seen[g.id]=true}
       }
       numRanges++
      }
     }
    }
    t.Logf("LR667 row family=%s cap=%d near=%t frames=%d accepted_groups=%d stock_payload=%d grouped_payload_plus_directory=%d stock_uniform_frame_bytes=%d group_uniform_frame_bytes=%d read_4k_requests=%d stock_4k_payload=%d group_4k_payload=%d",family,cap,near,len(seq),groups,single,total,soloRead,sumRead,numRanges,rangeStock,rangeGroup)
   }
  }
 }
}
