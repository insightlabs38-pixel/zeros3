package main
import(
 "bytes"
 "encoding/binary"
 "math"
 "os"
 "path/filepath"
 "sort"
 "testing"
 "time"
)
type shortSpec1041 struct{ref,mode int;score float64}
func score1041(a,b []byte,w,mode int)float64{
 rows:=len(a)/w;spans:=min(4,max(1,rows/32));var h [3][8][256]uint16;count:=0
 for j:=range spans{
  n:=min(32,rows);start:=j*(rows-n)/max(1,spans-1)
  var prev [8]byte
  for i:=range n{
   at:=(start+i)*w;var x [8]byte
   if mode==0{for k:=range w{x[k]=a[at+k]^b[at+k]}}else{big:=mode==2;store1030(x[:w],number1030(a[at:at+w],big)-number1030(b[at:at+w],big),big)}
   for k:=range w{h[0][k][x[k]]++;h[1][k][x[k]-prev[k]]++;h[2][k][x[k]^prev[k]]++;prev[k]=x[k]};count++
  }
 }
 best:=math.Inf(1)
 for p:=range 3{cost:=0.;for k:=range w{for _,v:=range h[p][k]{if v>0{q:=float64(v)/float64(count);cost-=q*math.Log2(q)}}};best=min(best,cost)}
 return best
}
func actual1041(rx *rxEncoder,cols [][]byte,i,w int,sp []shortSpec1041,stock int,t *testing.T)(int,int){
 best,selected:=stock,0
 for _,x:=range sp{
  r:=residual1030(cols[i],cols[x.ref],w,x.mode,false);rx.col=r;shape:=rx.refine(rxField{w:w,be:x.mode==2});p:=rx.nx.encode(nil,r,shape);rawMode:=len(p)==0||len(p)>=len(r);if rawMode{p=r}
  l:=uint64(0);if !rawMode{l=uint64(len(p))};price:=len(p)+len(binary.AppendUvarint(nil,l))+2
  if price>=best{continue}
  dec:=make([]byte,len(r));if rawMode{copy(dec,p)}else if !nxDecode(dec,p){t.Fatal("numeric residual")}
  if !bytes.Equal(dec,r)||!bytes.Equal(residual1030(dec,cols[x.ref],w,x.mode,true),cols[i]){t.Fatal("exact inverse")}
  best=price;selected=1
 }
 return stock-best,selected
}
func TestBacklogRowShort1041(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1041_ROOT")
 files:=[]string{"rows122/fixtures/pdal-liblas-test-real-dev-28.bin","rows122/fixtures/pdal-autzen-real-dev-34.bin","rows122/fixtures/pdal-liblas-test-real-hold-28.bin","rows122/fixtures/pdal-autzen-real-hold-34.bin","rows122/fixtures/pdal-color-control-34.bin","rowpredict1030-study/corpus/hlsp_tess-data-alerts_tess_phot_00025155310-s01_tess_v1_lc.fits","rowpredict1030-study/corpus/kplr010666592-2009131110544_slc.fits"}
 comp:=newPackCompressor();comp.static,comp.num,comp.tab=true,true,true
 for _,f:=range files{
  raw,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)};trials:=6;if len(raw)<65536{trials=1};sel:=0
  for q:=range trials{
   at:=q*(len(raw)-min(65536,len(raw)))/max(1,trials-1);body:=raw[at:at+min(65536,len(raw)-at)]
   z,codec:=comp.encodeAlone(body);z=bytes.Clone(z);if codec!=packCodecTable||z[0]!=tbRows{continue};sel++
   full:=make([]byte,len(body));if !tbDecode(full,z)||!bytes.Equal(full,body){t.Fatal("native body")}
   s,ok:=pro1022Parse(z,len(body));if !ok{t.Fatal("binary column shape")}
   cur:=s.data;cols:=make([][]byte,len(s.widths));prices:=make([]int,len(cols));off:=0
   for i,c:=range s.widths{w:=1<<c;l,k:=binary.Uvarint(cur);if k<=0{t.Fatal("length")};size:=int(l);if size==0{size=s.n*w};if size>len(cur)-k{t.Fatal("span")};prices[i]=size+k;cur=cur[size+k:];x:=make([]byte,s.n*w);for j:=range s.n{a:=s.start+j*s.row+off;copy(x[j*w:j*w+w],body[a:a+w])};cols[i]=x;off+=w}
   if len(cur)!=0{t.Fatal("column boundary")}
   gains,attempts:=[3]int{},[3]int{};wall:=[3]time.Duration{};var rank time.Duration
   for i,c:=range s.widths{
    w:=1<<c;first,last:=-1,-1;for j:=0;j<i;j++{if s.widths[j]==c{if first<0{first=j};last=j}};if last<0{continue}
    refs:=[]int{last};if first!=last{refs=append(refs,first)}
    st:=time.Now();all:=[]shortSpec1041{};for _,j:=range refs{for mode:=0;mode<3;mode++{all=append(all,shortSpec1041{j,mode,score1041(cols[i],cols[j],w,mode)})}};ranked:=append([]shortSpec1041(nil),all...);sort.SliceStable(ranked,func(a,b int)bool{return ranked[a].score<ranked[b].score});rank+=time.Since(st)
    var priceRX [3]rxEncoder
    for phase:=0;phase<3;phase++{m:=(phase+q+i)%3;sp:=all;if m!=0{sp=ranked[:min(len(ranked),m)]};st:=time.Now();g,_:=actual1041(&priceRX[m],cols,i,w,sp,prices[i],t);wall[m]+=time.Since(st);gains[m]+=g;attempts[m]+=len(sp)}
   }
   for i:=range gains{gains[i]=max(0,gains[i]-8)}
   t.Logf("rowshort1041 fixture=%s record=%d native=%d oracle_gain=%d top1_gain=%d top2_gain=%d oracle_trials=%d top1_trials=%d top2_trials=%d oracle_ns=%d selector_ns=%d top1_ns=%d top2_ns=%d",f,q,len(z),gains[0],gains[1],gains[2],attempts[0],attempts[1],attempts[2],wall[0].Nanoseconds(),rank.Nanoseconds(),(rank+wall[1]).Nanoseconds(),(rank+wall[2]).Nanoseconds())
  }
  t.Logf("rowshort1041 selection fixture=%s selected=%d tried=%d",f,sel,trials)
 }
}
