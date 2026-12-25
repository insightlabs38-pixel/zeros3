package main

import(
 "bytes"
 "encoding/binary"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func number1030(b []byte,big bool)(n uint64){if big{for _,c:=range b{n=n<<8|uint64(c)}}else{for i,c:=range b{n|=uint64(c)<<(i*8)}};return}
func store1030(b []byte,n uint64,big bool){for i:=range b{j:=i;if big{j=len(b)-1-i};b[j]=byte(n);n>>=8}}
func residual1030(a,b []byte,w,mode int,reverse bool)[]byte{
 out:=make([]byte,len(a))
 if mode==0{for i:=range a{out[i]=a[i]^b[i]};return out}
 big:=mode==2;for i:=0;i<len(a);i+=w{x,y:=number1030(a[i:i+w],big),number1030(b[i:i+w],big);if reverse{x+=y}else{x-=y};store1030(out[i:i+w],x,big)}
 return out
}
func TestBacklogRowPredict1030(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1030_ROOT")
 files:=[]string{"rows122/fixtures/pdal-liblas-test-real-dev-28.bin","rows122/fixtures/pdal-autzen-real-dev-34.bin","rows122/fixtures/pdal-liblas-test-real-hold-28.bin","rows122/fixtures/pdal-autzen-real-hold-34.bin","rowpredict1030-study/corpus/hlsp_tess-data-alerts_tess_phot_00025155310-s01_tess_v1_lc.fits","rowpredict1030-study/corpus/kplr010666592-2009131110544_slc.fits"}
 comp:=newPackCompressor();comp.static,comp.num,comp.tab=true,true,true
 for _,f:=range files{
  raw,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)}
  sel:=0
  for q:=range 6{
   at:=q*(len(raw)-min(65536,len(raw)))/5;body:=raw[at:at+min(65536,len(raw)-at)]
   z,codec:=comp.encodeAlone(body);z=bytes.Clone(z);if codec!=packCodecTable||z[0]!=tbRows{continue};sel++
   full:=make([]byte,len(body));if !tbDecode(full,z)||!bytes.Equal(full,body){t.Fatal("full native exact")}
   s,ok:=pro1022Parse(z,len(body));if !ok{t.Fatal("shape")}
   cur:=s.data;cols:=make([][]byte,len(s.widths));prices:=make([]int,len(cols));off:=0
   for i,c:=range s.widths{w:=1<<c;l,k:=binary.Uvarint(cur);if k<=0{t.Fatal("length")};size:=int(l);if size==0{size=s.n*w};if size>len(cur)-k{t.Fatal("span")};prices[i]=size+k;cur=cur[size+k:];x:=make([]byte,s.n*w);for j:=range s.n{p:=s.start+j*s.row+off;copy(x[j*w:j*w+w],body[p:p+w])};cols[i]=x;off+=w}
   if len(cur)!=0{t.Fatal("column boundary")}
   var rx rxEncoder;gain,changes,tried:=0,0,0;st:=time.Now()
   for i,c:=range s.widths{
    w:=1<<c;first,last:=-1,-1;for j:=0;j<i;j++{if s.widths[j]==c{if first<0{first=j};last=j}}
    if last<0{continue};refs:=[]int{last};if first!=last{refs=append(refs,first)}
    best:=prices[i];var residual,bestPayload []byte;bestRef,bestMode:=-1,0;storedRaw:=false
    for _,j:=range refs{for mode:=0;mode<3;mode++{
     tried++;r:=residual1030(cols[i],cols[j],w,mode,false);rx.col=r;shape:=rx.refine(rxField{w:w,be:mode==2});p:=rx.nx.encode(nil,r,shape);rawMode:=len(p)==0||len(p)>=len(r);if rawMode{p=r}
     var l uint64;if !rawMode{l=uint64(len(p))}
     price:=len(p)+len(binary.AppendUvarint(nil,l))+2 // ref ordinal and transform flags
     if price<best{best=price;bestRef,bestMode=j,mode;residual=r;bestPayload=bytes.Clone(p);storedRaw=rawMode}
    }}
    if bestRef>=0{
     dec:=make([]byte,len(residual));if storedRaw{copy(dec,bestPayload)}else if !nxDecode(dec,bestPayload){t.Fatal("residual decode")}
     if !bytes.Equal(dec,residual)||!bytes.Equal(residual1030(dec,cols[bestRef],w,bestMode,true),cols[i]){t.Fatal("whole exact residual inverse")}
     changes++;gain+=prices[i]-best
    }
   }
   extra:=time.Since(st);net:=max(0,gain-8) // fixed per-record directory/type overhead
   t.Logf("rowpredict1030 fixture=%s record=%d bytes=%d native=%d candidate=%d gross_gain=%d net_gain=%d fields=%d selected_fields=%d trials=%d extra_ns=%d",f,q,len(body),len(z),len(z)-net,gain,net,len(cols),changes,tried,extra.Nanoseconds())
  }
  t.Logf("rowpredict1030 selection fixture=%s selected=%d tried=6",f,sel)
 }
}
