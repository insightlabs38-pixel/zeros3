package main
import("bytes";"context";"crypto/sha256";"encoding/json";"encoding/hex";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBPhysical4377(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type section struct{Num int;Offset,Length int64;SHA string}
 type field struct{Product,Grid,Representation,Bitmap,BitmapRef,Data *int64;Packing,BitmapType,GridTemplate,ProductTemplate *int;Values,Points *int64}
 type msg struct{Offset,Length int64;Edition int;SHA,IndicatorSHA,EndSHA string;Sections []section;Fields []field}
 type file struct{File,SHA string;Size int64;Messages []msg;Padding []section}
 var panel struct{Rows []file}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4375/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),f.File));must(e);if sha256.Sum256(b)!=id(f.SHA){t.Fatal("source")};data[f.File]=b;must(w.Apply(&FileTreeOp{Op:"put",Path:"/"+f.File,Data:b}))}
 root,e:=w.Commit();must(e);must(w.Close())
 lim:=GRIBPhysicalLimits{SourceBytes:32<<20,MessageBytes:32<<20,ReadBytes:32<<20,VerifyBytes:32<<20,Messages:2048,Sections:20000,Fields:2048}
 messages,fields,ed1,ed2,pads,sections:=0,0,0,0,0,0;var padBytes,readBytes int64
 num:=func(p *int64)int64{if p==nil{return -1};return *p};small:=func(p *int)int{if p==nil{return -1};return *p}
 for _,f:=range panel.Rows{
  raw:=data[f.File];v,e:=s.FileTreeOpenGRIBPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),id(f.SHA),f.Size,lim);must(e)
  ms,ps:=v.Messages(),v.Padding();if len(ms)!=len(f.Messages)||len(ps)!=len(f.Padding){t.Fatal("directory",f.File)}
  for i,q:=range f.Messages{
   g:=ms[i];if g.Offset!=q.Offset||g.Length!=q.Length||g.Edition!=q.Edition||g.SHA!=id(q.SHA)||g.IndicatorSHA!=id(q.IndicatorSHA)||g.EndSHA!=id(q.EndSHA)||len(g.Sections)!=len(q.Sections)||len(g.Fields)!=len(q.Fields){t.Fatal("message",f.File,i)}
   for j,h:=range q.Sections{d:=g.Sections[j];if d.Number!=h.Num||d.Offset!=h.Offset||d.Length!=h.Length||d.SHA!=id(h.SHA){t.Fatal("section",f.File,i,j)}
    // Every exact section is authenticated, a middle selected span returned.
    off:=h.Length/3;n:=min(int64(31),h.Length-off);p,e:=v.ReadSection(ctx,i,j,off,n);must(e);if !bytes.Equal(p,raw[h.Offset+off:h.Offset+off+n]){t.Fatal("selected section")};readBytes+=n;sections++
   }
   for j,h:=range q.Fields{d:=g.Fields[j];if d.Product!=num(h.Product)||d.Grid!=num(h.Grid)||d.Representation!=num(h.Representation)||d.Bitmap!=num(h.Bitmap)||d.BitmapRef!=num(h.BitmapRef)||d.Data!=num(h.Data)||d.Packing!=small(h.Packing)||d.BitmapType!=small(h.BitmapType)||d.GridTemplate!=small(h.GridTemplate)||d.ProductTemplate!=small(h.ProductTemplate)||d.Values!=num(h.Values)||d.Points!=num(h.Points){t.Fatal("field",f.File,i,j,d,h)};fields++}
   messages++;if g.Edition==1{ed1++}else{ed2++}
  }
  for i,h:=range f.Padding{p:=ps[i];if p.Offset!=h.Offset||p.Length!=h.Length||p.SHA!=id(h.SHA){t.Fatal("padding")};pads++;padBytes+=p.Length}
  ms[0].Sections[0].Offset=-1;ms[0].Fields[0].Product=-1;if v.Messages()[0].Sections[0].Offset<0||v.Messages()[0].Fields[0].Product<0{t.Fatal("mutable returned directory")}
  must(v.Close());if p,e:=v.ReadSection(ctx,0,0,0,0);e==nil||p!=nil{t.Fatal("closed")}
 }
 if len(panel.Rows)!=30||messages!=732||fields!=732||ed1!=638||ed2!=94||pads!=699||padBytes!=45600{t.Fatal("actual corpus",messages,fields,ed1,ed2,pads,padBytes)}
 raw:=append([]byte(nil),data["alternate-scanning.grib"]...);digest:=sha256.Sum256(raw)
 v,e:=OpenGRIBPhysical(ctx,bytes.NewReader(raw),int64(len(raw)),digest,lim);must(e);sec:=v.Messages()[0].Sections[0];raw[sec.Offset+sec.Length-1]^=1
 if p,e:=v.ReadSection(ctx,0,0,0,1);e==nil||p!=nil{t.Fatal("changed unselected byte")};raw[sec.Offset+sec.Length-1]^=1
 bad:=func(b []byte,h [32]byte,l GRIBPhysicalLimits){if q,e:=OpenGRIBPhysical(ctx,bytes.NewReader(b),int64(len(b)),h,l);e==nil||q!=nil{t.Fatal("invalid admitted")}}
 wrong:=digest;wrong[0]^=1;bad(raw,wrong,lim)
 for _,at:=range []int{0,7,8,15,int(v.Messages()[0].Offset+v.Messages()[0].Length-1),len(raw)-1}{b:=append([]byte(nil),raw...);b[at]^=128;bad(b,sha256.Sum256(b),lim)}
 b=append([]byte(nil),raw[:int(v.Messages()[0].Length)-1]...);bad(b,sha256.Sum256(b),lim)
 for _,l:=range []GRIBPhysicalLimits{{SourceBytes:lim.SourceBytes,MessageBytes:lim.MessageBytes,ReadBytes:lim.ReadBytes,VerifyBytes:lim.VerifyBytes,Messages:lim.Messages,Sections:1,Fields:lim.Fields},{SourceBytes:lim.SourceBytes,MessageBytes:1,ReadBytes:lim.ReadBytes,VerifyBytes:lim.VerifyBytes,Messages:lim.Messages,Sections:lim.Sections,Fields:lim.Fields}}{bad(raw,digest,l)}
 cx,cancel:=context.WithCancel(ctx);cancel();if q,e:=OpenGRIBPhysical(cx,bytes.NewReader(raw),int64(len(raw)),digest,lim);e==nil||q!=nil{t.Fatal("cancel")}
 t.Logf("actual files=%d messages=%d fields=%d sections=%d padding spans=%d bytes=%d selected bytes=%d",len(panel.Rows),messages,fields,sections,pads,padBytes,readBytes)
}
