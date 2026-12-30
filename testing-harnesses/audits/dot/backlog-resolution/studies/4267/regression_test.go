package main
import("bytes";"compress/flate";"context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"reflect";"testing")
type d4267 struct{First,Last []byte;Path string;Offset,Size int64;Semantic,Wire [32]byte;Keys int}
type cohort4267 struct{Name string;Pages []d4267}
func prefix4267(a,b []byte)int{n:=0;for n<len(a)&&n<len(b)&&a[n]==b[n]{n++};return n}
func encode4267(ds []cohort4267,front bool)[]byte{
 p:=[]byte("KDR1");if front{p=append(p,1)}else{p=append(p,0)}
 put:=func(v uint64){p=binary.AppendUvarint(p,v)}
 raw:=func(b []byte){put(uint64(len(b)));p=append(p,b...)}
 key:=func(prev,b []byte){n:=0;if front{n=prefix4267(prev,b)};put(uint64(n));raw(b[n:])}
 put(uint64(len(ds)))
 for ci,d:=range ds{raw([]byte(d.Name));put(uint64(len(d.Pages)));var prev []byte
  for _,q:=range d.Pages{key(prev,q.First);key(q.First,q.Last);prev=q.Last
   var c,g int;if _,e:=fmt.Sscanf(q.Path,"/index-%d-group-%d",&c,&g);e!=nil||c!=ci||g<0{panic("group")}
   put(uint64(g));put(uint64(q.Offset));put(uint64(q.Size));put(uint64(q.Keys));p=append(p,q.Semantic[:]...);p=append(p,q.Wire[:]...)
  }
 }
 return p
}
func decode4267(p []byte)[]cohort4267{
 if len(p)<5||string(p[:4])!="KDR1"||p[4]>1{panic("directory")}
 c:=exactKeyCursor{p:p[5:]}
 u:=func()uint64{x,e:=c.u();if e!=nil{panic(e)};return x}
 raw:=func()[]byte{n:=u();if n>1<<20{panic("cap")};b,e:=c.take(int(n));if e!=nil{panic(e)};return bytes.Clone(b)}
 key:=func(prev []byte)[]byte{n:=u();if n>uint64(len(prev)){panic("prefix")};suffix:=raw();out:=make([]byte,int(n)+len(suffix));copy(out,prev[:n]);copy(out[n:],suffix);return out}
 nc:=u();if nc>10000{panic("cohort cap")};ds:=make([]cohort4267,nc)
 for i:=range ds{ds[i].Name=string(raw());n:=u();if n>1<<20{panic("page cap")};ds[i].Pages=make([]d4267,n);var prev []byte
  for j:=range ds[i].Pages{q:=&ds[i].Pages[j];q.First=key(prev);q.Last=key(q.First);prev=q.Last;q.Path=fmt.Sprintf("/index-%d-group-%d",i,u());q.Offset=int64(u());q.Size=int64(u());q.Keys=int(u());b,e:=c.take(64);if e!=nil{panic(e)};copy(q.Semantic[:],b);copy(q.Wire[:],b[32:])}
 }
 if c.at!=len(c.p){panic("trailing")};return ds
}
func TestBacklogKeyDir4267(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var mf []struct{File,ContentSHA string;Offset,Size int64;Keys,Postings int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json");must(e);must(json.Unmarshal(b,&mf))
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"),"pages.bin"));must(e)
 l:=ExactKeyPageLimits{Keys:32768,Postings:32768,KeyBytes:1<<20,PayloadBytes:4<<20,WireBytes:4<<20,TotalKeyBytes:16<<20}
 var base []cohort4267;sumKeys,totalWire:=0,0
 for _,m:=range mf{b:=raw[m.Offset:m.Offset+m.Size];h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=m.ContentSHA{t.Fatal("source")}
  c:=exactKeyCursor{p:b};a:=make([]ExactKeyPageEntry,m.Keys)
  for i:=range a{n,e:=c.count(l.KeyBytes);must(e);key,e:=c.take(n);must(e);n,e=c.count(l.Postings);must(e);ords:=make([]uint64,n);for j:=range ords{ords[j],e=c.u();must(e)};a[i]=ExactKeyPageEntry{bytes.Clone(key),ords}}
  if c.at!=len(b){t.Fatal("extent")};wire,sem,e:=EncodeExactKeyPage(ctx,a,l);must(e);if sem!=h{t.Fatal("semantic")}
  if len(base)==0||base[len(base)-1].Name!=m.File{base=append(base,cohort4267{Name:m.File})};q:=&base[len(base)-1]
  q.Pages=append(q.Pages,d4267{First:a[0].Key,Last:a[len(a)-1].Key,Size:int64(len(wire)),Semantic:sem,Wire:sha256.Sum256(wire),Keys:len(a)});sumKeys+=len(a);totalWire+=len(wire)
 }
 if sumKeys!=327128||totalWire!=4465225||len(base)!=11{t.Fatal("inventory")}
 zip:=func(b []byte)int{var z bytes.Buffer;w,e:=flate.NewWriter(&z,3);must(e);_,e=w.Write(b);must(e);must(w.Close());return z.Len()}
 for _,width:=range []int64{0,16<<10,64<<10,256<<10}{
  for ci:=range base{var at int64;g:=0;for i:=range base[ci].Pages{q:=&base[ci].Pages[i];if at>0&&(width==0||q.Size>width-at){g++;at=0};q.Path=fmt.Sprintf("/index-%d-group-%d",ci,g);q.Offset=at;at+=q.Size}}
  j,e:=json.Marshal(base);must(e);plain:=encode4267(base,false);front:=encode4267(base,true)
  if !reflect.DeepEqual(decode4267(plain),base)||!reflect.DeepEqual(decode4267(front),base){t.Fatal("directory full reconstruction")}
  t.Logf("actual width=%d pages=%d keys=%d json=%d/%d binary=%d/%d front=%d/%d",width,len(mf),sumKeys,len(j),zip(j),len(plain),zip(plain),len(front),zip(front))
 }
}
