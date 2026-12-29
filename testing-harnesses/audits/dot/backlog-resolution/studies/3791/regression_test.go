package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"os";"sort";"testing")
type page3791 struct{off,end int64;header,rg,col,typ int}
func TestBacklogNativePagedParquetDirectory3791(t *testing.T){
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3731/out/producer.json");if e!=nil{t.Fatal(e)}
 var rows []struct{Name,Path,SHA string}
 if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,x:=range rows{t.Run(x.Name,func(t *testing.T){
  raw,e:=os.ReadFile(x.Path);if e!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=x.SHA{t.Fatal("actual producer")}
  lim:=repStructuredParquetLimits();f,e:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim);if e!=nil{t.Fatal(e)}
  var pages []page3791
  for ri,g:=range f.RowGroups{for ci:=range g.Chunks{c:=&g.Chunks[ci];e=f.Pages(bytes.NewReader(raw),c,func(p *repPQPage,hdr []byte)error{
   if len(hdr)!=p.HdrLen||!bytes.Equal(hdr,raw[p.Off:p.PayloadOff()]){t.Fatal("actual raw page header")}
   pages=append(pages,page3791{p.Off,p.End(),p.HdrLen,ri,ci,int(p.Type)});return nil
  });if e!=nil{t.Fatal(e)}}}
  sort.Slice(pages,func(i,j int)bool{return pages[i].off<pages[j].off})
  if x.Name=="cols256-rg8-mixed.parquet"&&len(pages)!=98304{t.Fatal("actual over-cap control",len(pages))}
  prev:=int64(0);for _,p:=range pages{if p.off<prev||p.end<=p.off||p.end>f.FooterOff{t.Fatal("native page span overlap")};prev=p.end}
  type segment struct{start,end int64;wire []byte;digest [32]byte;count int}
  for _,capPages:=range []int{256,1024,4096,65536}{
   var dirs []segment
   for i:=0;i<len(pages);i+=capPages{
    a:=pages[i:min(i+capPages,len(pages))];d:=segment{start:a[0].off,end:a[len(a)-1].end,count:len(a)}
    last:=d.start
    for _,p:=range a{
     for _,v:=range []uint64{uint64(p.off-last),uint64(p.end-p.off),uint64(p.header),uint64(p.rg),uint64(p.col),uint64(p.typ)}{d.wire=binary.AppendUvarint(d.wire,v)};last=p.end
    }
    d.digest=sha256.Sum256(d.wire);dirs=append(dirs,d)
   }
   parse:=func(d segment)([]page3791,error){
    if d.digest!=sha256.Sum256(d.wire){return nil,fmt.Errorf("directory digest")}
    rd:=bytes.NewReader(d.wire);last:=d.start;out:=make([]page3791,0,d.count)
    for range d.count{var v [6]uint64;for i:=range v{q,e:=binary.ReadUvarint(rd);if e!=nil||q>uint64(len(raw)){return nil,fmt.Errorf("directory bound")};v[i]=q}
     off:=last+int64(v[0]);end:=off+int64(v[1]);if off<last||end<=off||end>d.end||v[2]>v[1]{return nil,fmt.Errorf("directory extent")}
     out=append(out,page3791{off,end,int(v[2]),int(v[3]),int(v[4]),int(v[5])});last=end
    }
    if rd.Len()!=0||last!=d.end{return nil,fmt.Errorf("directory terminal")};return out,nil
   }
   h:=sha256.New();pos:=int64(0);n,metadata:=0,0
   for _,d:=range dirs{p,e:=parse(d);if e!=nil{t.Fatal(e)};metadata+=len(d.wire)+64 // test manifest start/end, count, digest + overhead
    for _,q:=range p{if q!=pages[n]{t.Fatal("page identity")};h.Write(raw[pos:q.off]);h.Write(raw[q.off:q.end]);pos=q.end;n++}
   }
   h.Write(raw[pos:]);if n!=len(pages)||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("complete source SHA")}
   selectedBytes:=0
   for _,idx:=range []int{0,len(pages)/4,len(pages)/2,3*len(pages)/4,len(pages)-1}{
    pick:=pages[idx]
    j:=sort.Search(len(dirs),func(i int)bool{return dirs[i].end>pick.off})
    if j==len(dirs)||dirs[j].start>pick.off{t.Fatal("directory routing")}
    p,e:=parse(dirs[j]);if e!=nil{t.Fatal(e)}
    found:=false;for _,v:=range p{if v==pick{found=true;break}};if !found{t.Fatal("selective page identity")};selectedBytes+=len(dirs[j].wire)+64
   }
   bad:=dirs[0];bad.wire=bytes.Clone(bad.wire);bad.wire[0]^=1;if _,e:=parse(bad);e==nil{t.Fatal("wrong directory digest")}
   if _,e:=io.Copy(io.Discard,bytes.NewReader(raw));e!=nil{t.Fatal(e)}
   t.Logf("actual pages=%d cap=%d directory=%d metadata=%d selected5=%d raw=%d footer=%d",len(pages),capPages,len(dirs),metadata,selectedBytes,len(raw),f.FooterLen)
  }
 })}
}
