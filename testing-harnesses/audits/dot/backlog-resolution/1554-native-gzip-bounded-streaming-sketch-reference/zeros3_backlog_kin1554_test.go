package main

import("bytes";"compress/gzip";"crypto/sha256";"debug/elf";"fmt";"io";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"testing";"time";"encoding/binary")
type kcase1554 struct{name,family string;raw,logical []byte;man manifestV1;rawK,logicalK kinSketch;rawA,logicalA,tokenA []uint64}
type kmem1554 map[[32]byte][]byte
func (m kmem1554)Size(id [32]byte)(int64,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return int64(len(b)),nil}
func (m kmem1554)ReadAt(id [32]byte,p []byte,off int64)(int,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return bytes.NewReader(b).ReadAt(p,off)}
func gz1554(t *testing.T,p []byte,level int)[]byte{var z bytes.Buffer;g,e:=gzip.NewWriterLevel(&z,level);if e!=nil{t.Fatal(e)};if _,e=g.Write(p);e!=nil{t.Fatal(e)};if e=g.Close();e!=nil{t.Fatal(e)};return z.Bytes()}
func score1554(a,b kinSketch)int64{var score int64;j:=newKinJoin([]kinSketch{a});j.cover(b,func(_ int32,n int64){score=n});return score}
func sketchVotes1554(a,b []uint64)int64{n:=int64(0);for _,v:=range a{if slices.Contains(b,v){n++}};return n}
func controlled1554(t *testing.T)[]kcase1554{
 var rows []kcase1554
 add:=func(name,family string,p []byte){for _,l:=range []int{1,6}{z:=gz1554(t,p,l);if len(z)<kinMin{t.Fatal("short real compressed",name,len(z))};rows=append(rows,kcase1554{name:fmt.Sprintf("%s-l%d",name,l),family:family,raw:z,logical:p})}}
 for _,v:=range []int{179,183,187,191,195}{b,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",v));if e!=nil||len(b)<1<<20{t.Fatal("pinned source",v,e)};at:=(len(b)-(1<<20))/3;add(fmt.Sprintf("source-%d",v),"owner-source",b[at:at+(1<<20)])}
 root:=runtime.GOROOT();for _,name:=range []string{"go","gofmt","compile"}{p:=filepath.Join(root,"bin",name);if name=="compile"{p=filepath.Join(root,"pkg","tool","linux_amd64",name)};f,e:=elf.Open(p);if e!=nil{t.Fatal(e)};b,e:=f.Section(".text").Data();f.Close();if e!=nil||len(b)<512<<10{t.Fatal(e,len(b))};add(name,"elf-"+name,b[:512<<10])}
 // Real differing source/binary families, deterministic interleaving rather than chronology or filename clues.
 r:=rand.New(rand.NewPCG(1554,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
return rows
}
func genuine1554(t *testing.T)[]kcase1554{

 var rows []kcase1554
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
 for _,r:=range inventory{z,e:=os.ReadFile(filepath.Join("/usr/share",r.name));if e!=nil{t.Fatal(e)};if len(z)<kinMin||len(z)>1<<20{t.Fatal("fixture geometry",r.name,len(z))};g,e:=gzip.NewReader(bytes.NewReader(z));if e!=nil{t.Fatal(e)};p,e:=io.ReadAll(io.LimitReader(g,16<<20+1));g.Close();if e!=nil||len(p)>16<<20{t.Fatal("exact fixture",r.name,e)};rows=append(rows,kcase1554{name:r.name,family:r.family,raw:z,logical:p})}
 // Actual installed gzip assets, deterministic anonymized arrival order. Family labels are reporting-only.
 r:=rand.New(rand.NewPCG(1554,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
return rows
}


func streamed1554(r kcase1554,bufN int)(kinSketch,error){
 var z=bytes.NewReader(r.raw)
 g,e:=gzip.NewReader(z);if e!=nil{return kinSketch{},e};defer g.Close();g.Multistream(false)
 p:=rsDefaultParams();sz:=int64(binary.LittleEndian.Uint32(r.raw[len(r.raw)-4:]));if sz!=int64(len(r.logical)){return kinSketch{},fmt.Errorf("fixture size")}
 lvl:=p.level(sz);buf:=make([]byte,bufN+rsWindow-1);var fs []rsFeat;tail:=0;off:=int64(0);h:=sha256.New()
 for{n,e:=g.Read(buf[tail:]);if n>0{h.Write(buf[tail:tail+n]);w:=buf[:tail+n];fs=rsScan(fs,w,0,len(w)-rsWindow+1,off-int64(tail),&lvl,2*p.MaxFeat);off+=int64(n);if off>sz{return kinSketch{},fmt.Errorf("size exceeded")};tail=min(rsWindow-1,len(w));copy(buf,w[len(w)-tail:])}
 if e==io.EOF{break};if e!=nil{return kinSketch{},e};if n==0{return kinSketch{},io.ErrNoProgress}}
 if off!=sz||z.Len()!=0||!bytes.Equal(h.Sum(nil),func()[]byte{x:=sha256.Sum256(r.logical);return x[:]}()){return kinSketch{},fmt.Errorf("exact decoded original")}
 return newKinSketch(sha256.Sum256(r.raw),rsNorm(fs,lvl),lvl),nil
}
func panel1554(t *testing.T,label string,rows []kcase1554){
 p:=rsDefaultParams();var fullNS,streamNS,fullAlloc,streamAlloc int64;var fullEqual int
 for _,x:=range rows{runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
 g,e:=gzip.NewReader(bytes.NewReader(x.raw));if e!=nil{t.Fatal(e)};raw,e:=io.ReadAll(g);g.Close();if e!=nil||!bytes.Equal(raw,x.logical){t.Fatal("exact full",e)};f,l:=p.features(raw);full:=newKinSketch(sha256.Sum256(x.raw),f,l);fullNS+=time.Since(st).Nanoseconds();runtime.ReadMemStats(&b);fullAlloc+=int64(b.TotalAlloc-a.TotalAlloc)
 _,fs,lv,e:=p.sketchFeaturesAt(bytes.NewReader(raw),int64(len(raw)),16);if e!=nil{t.Fatal(e)};want:=newKinSketch(sha256.Sum256(x.raw),fs,lv)
 if full.lvl==want.lvl&&slices.Equal(full.fps,want.fps){fullEqual++}
 for _,n:=range []int{4096,64<<10,1<<20}{runtime.GC();runtime.ReadMemStats(&a);st=time.Now();got,e:=streamed1554(x,n);ns:=time.Since(st).Nanoseconds();runtime.ReadMemStats(&b);alloc:=int64(b.TotalAlloc-a.TotalAlloc);if e!=nil||got.lvl!=want.lvl||!slices.Equal(got.fps,want.fps){t.Fatal("exact native sequential reference",x.name,n,e)};if n==64<<10{streamNS+=ns;streamAlloc+=alloc};t.Logf("stream1554 cohort=%s name=%s buf=%d logical=%d ns=%d alloc=%d fps=%d",label,x.name,n,len(raw),ns,alloc,len(got.fps))}
 }
 t.Logf("aggregate1554 cohort=%s cases=%d full_native_equal=%d full_ns=%d stream64_ns=%d full_alloc=%d stream64_alloc=%d",label,len(rows),fullEqual,fullNS,streamNS,fullAlloc,streamAlloc)
}
func TestBacklogKinStreaming1554(t *testing.T){
 panel1554(t,"controlled",controlled1554(t));panel1554(t,"genuine",genuine1554(t))
 var large []kcase1554;for _,v:=range []int{191,195}{r,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",v));if e!=nil{t.Fatal(e)};large=append(large,kcase1554{name:fmt.Sprintf("owner-whole-%d",v),raw:gz1554(t,r,6),logical:r})}
 panel1554(t,"whole-owner",large)
}
