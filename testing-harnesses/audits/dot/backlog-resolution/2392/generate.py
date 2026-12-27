from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('2378','2392').replace('TestBacklogNativeCausalSparse2392','TestBacklogNativeSparseRouted2392')
s=s.replace('import("bytes";','import("bytes";"compress/zlib";')
s=s.replace('Coords,Pages []sparsePage2392}', 'Coords,Pages []sparsePage2392;Route sparsePage2392}')
a=''' const cap=1024
 type row'''
b=''' const cap=1024
 route:=func(slots []uint64)[]byte{
  count:=(len(slots)+cap-1)/cap; width:=(count+7)/8
  mask:=make([]byte,(mf.Rows+mf.Cols)*width)
  for i,k:=range slots{page:=i/cap;r,c:=int(k)/mf.Cols,int(k)%mf.Cols;mask[r*width+page/8]|=1<<uint(page%8);mask[(mf.Rows+c)*width+page/8]|=1<<uint(page%8)}
  var z bytes.Buffer;zw,e:=zlib.NewWriterLevel(&z,6);must(e);_,e=zw.Write(mask);must(e);must(zw.Close());return z.Bytes()
 }
 decodeRoute:=func(z []byte,n int)[]byte{r,e:=zlib.NewReader(bytes.NewReader(z));must(e);p,e:=io.ReadAll(r);must(e);must(r.Close());if len(p)!=(mf.Rows+mf.Cols)*((n+7)/8){t.Fatal("routing geometry")};return p}
 type row'''
assert a in s;s=s.replace(a,b,1)
s=s.replace('if len(universe)!=m.Slots{t.Fatal("directory coverage")}', '''if len(universe)!=m.Slots{t.Fatal("directory coverage")}
  rb:=get(rd,"/route.bin",m.Route);if !bytes.Equal(rb,route(universe)){t.Fatal("complete native routing relation")};_ = decodeRoute(rb,len(m.Pages))''',1)
a='''  if queries{for _,q:=range v.Queries{ind:=selectRows(full,q);if len(ind)!=q.Rows||sha(enc(ind))!=q.SHA{t.Fatal("source selection")}
   wanted:=map[int]bool{};for i,k:=range universe{r,c:=int(k)/mf.Cols,int(k)%mf.Cols;if r>=q.R0&&r<q.R1&&c>=q.C0&&c<q.C1{wanted[i/cap]=true}}
   var got []row;for i:=range m.Pages{if wanted[i]{got=append(got,selectRows(decode(i),q)...);selected+=int64(m.Pages[i].Bytes)}};sortrows(got);if !bytes.Equal(enc(got),enc(ind)){t.Fatal("exact selected native page")}
  }}
  return dirbytes,selected'''
b='''  if queries{
   dirbytes=0
   // Separate selected reader with only the trusted routing sidecar and selected page reads.
   qrd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer qrd.Close()
   for _,q:=range v.Queries{ind:=selectRows(full,q);if len(ind)!=q.Rows||sha(enc(ind))!=q.SHA{t.Fatal("source selection")}
    routed:=get(qrd,"/route.bin",m.Route);dirbytes+=int64(len(routed));weights:=decodeRoute(routed,len(m.Pages));width:=(len(m.Pages)+7)/8;a,b:=make([]byte,width),make([]byte,width)
    for j:=q.R0;j<q.R1;j++{for k:=range width{a[k]|=weights[j*width+k]}}
    for j:=q.C0;j<q.C1;j++{for k:=range width{b[k]|=weights[(mf.Rows+j)*width+k]}}
    var got []row
    for i:=range m.Pages{if a[i/8]&b[i/8]&(1<<uint(i%8))==0{continue}
     coord:=get(qrd,path("coordinates",i),m.Coords[i]);dirbytes+=int64(len(coord));p:=get(qrd,path("pages",i),m.Pages[i]);selected+=int64(len(p))
     n:=len(coord)/8;off:=(n+3)/4;if len(coord)%8!=0||off>len(p){t.Fatal("selected shape")}
     var rs []row;for j:=range n{x:=(p[j/4]>>uint(2*(j%4)))&3;if x==0{continue};var val uint64;if x==2{if off+8>len(p){t.Fatal("selected numeric length")};val=binary.LittleEndian.Uint64(p[off:]);off+=8}else if x!=1{t.Fatal("selected state")};rs=append(rs,row{binary.LittleEndian.Uint64(coord[j*8:]),x,val})};if off!=len(p){t.Fatal("selected tail")};got=append(got,selectRows(rs,q)...)
    };sortrows(got);if !bytes.Equal(enc(got),enc(ind)){t.Fatal("exact routed native selection")}
   }
  }
  return dirbytes,selected'''
assert a in s;s=s.replace(a,b,1)
s=s.replace('mb,e:=json.Marshal(m);must(e);write(w,"/meta.json",mb)', '''rb:=route(slots);m.Route=sparsePage2392{SHA:sha(rb),Bytes:len(rb)};if prior.Route!=m.Route{write(w,"/route.bin",rb)}
  mb,e:=json.Marshal(m);must(e);write(w,"/meta.json",mb)''',1)
s=s.replace('dirread+=db*int64(len(v.Queries))','dirread+=db',1)
Path(sys.argv[2]).write_text(s)
