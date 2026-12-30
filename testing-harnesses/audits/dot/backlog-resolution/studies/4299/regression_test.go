package main
import("bytes";"context";"crypto/sha256";"encoding/json";"encoding/binary";"fmt";"os";"path/filepath";"strconv";"testing")
func TestBacklogNativeDICOMPhysical4299(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type elem struct{Tag,SHA string;Offset,Value,End,Size int64;Declared uint32}
 type fixture struct{File,SourceSHA,Status,Syntax string;Bytes,DataOffset int64;NumberOfFrames uint64;Meta,Elements []elem;Pixel *struct{Offset,End int64;Declared uint32;RawSHA string;Fragments []struct{Item,Offset,Size int64;SHA string};Frames []struct{Frame,FragmentStart,FragmentCount int;Bytes int64;SHA string};FrameLayout string};Dir string}
 var rows []fixture
 for _,p:=range []struct{path,dir string}{{"studies/4297/out/result.json",filepath.Join(os.Getenv("ZS4296_INPUT"),"vendor/pydicom/data/test_files")},{"studies/4298/out/physical.json",os.Getenv("ZS4298_INPUT")}}{
  b,e:=os.ReadFile("/tmp/zs-resume/"+p.path);must(e);var f []fixture;must(json.Unmarshal(b,&f));for i:=range f{f[i].Dir=p.dir};rows=append(rows,f...)
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range rows{b,e:=os.ReadFile(filepath.Join(f.Dir,f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source")};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 type ctrl struct{path string;raw []byte;opaque bool}
 var controls []ctrl
 find:=func(name string)fixture{for _,f:=range rows{if f.File==name{return f}};t.Fatal("missing control");return fixture{}}
 add:=func(name string,b []byte,opaque bool){path:="/control-"+name;op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));controls=append(controls,ctrl{path,b,opaque})}
 bot:=find("bot-three-fragments.dcm")
 b:=append([]byte(nil),data[bot.File]...);binary.LittleEndian.PutUint32(b[bot.Pixel.Offset+8:],1);add("bot-offset",b,false)
 b=append([]byte(nil),data[bot.File]...);binary.LittleEndian.PutUint32(b[bot.Pixel.Offset+12:],0);add("bot-order",b,false)
 ext:=find("extended-offsets.dcm")
 b=append([]byte(nil),data[ext.File]...);for _,x:=range ext.Elements{if x.Tag=="7fe00002"{n:=binary.LittleEndian.Uint64(b[x.Value:]);binary.LittleEndian.PutUint64(b[x.Value:],n+2)}};add("extended-length",b,false)
 b=append([]byte(nil),data[bot.File]...);for _,x:=range bot.Elements{if x.Tag=="00280008"{b[x.Value]='4'}};add("frame-count",b,false)
 b=append([]byte(nil),data[bot.File]...);for _,x:=range bot.Meta{if x.Tag=="00020000"{binary.LittleEndian.PutUint32(b[x.Value:],^uint32(0))}};add("meta-extent",b,false)
 simple:=find("SC_rgb_small_odd.dcm")
 b=append([]byte(nil),data[simple.File]...);for _,x:=range simple.Meta{if x.Tag=="00020010"{a:=bytes.Index(b[x.Value:x.Value+x.Size],[]byte("1.2.840.10008.1.2.1"));if a<0{t.Fatal("syntax fixture")};b[x.Value+int64(a)+int64(len("1.2.840.10008.1.2.1"))-1]='9'}};add("unknown-syntax",b,true)
 root,e:=w.Commit();must(e);must(w.Close());lim:=DICOMPhysicalLimits{SourceBytes:32<<20,ReadBytes:2<<20,MetadataBytes:1<<20,Elements:100000,Fragments:10000,Depth:64}
 verified,refused,opaque,elems,frags,frames:=0,0,0,0,0,0
 for _,f:=range rows{raw:=data[f.File];h:=sha256.Sum256(raw);v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),h,int64(len(raw)),lim)
  if f.Status=="opaque/refused physical interpretation"{if e==nil||v!=nil{t.Fatal("expected strict refusal",f.File)};refused++;continue}
  must(e);l,e:=v.Layout();must(e);if l.Syntax!=f.Syntax||l.DataOffset!=f.DataOffset||len(l.Meta)!=len(f.Meta){t.Fatal("meta geometry",f.File)}
  check:=func(a DICOMPhysicalElement,b elem,meta bool){tag,e:=strconv.ParseUint(b.Tag,16,32);must(e);end:=b.End;if meta{end=b.Value+b.Size};if a.Tag!=uint32(tag)||a.Header!=b.Offset||a.Value!=b.Value||a.End!=end||!meta&&a.Declared!=b.Declared{t.Fatalf("element extent %s %x %+v %+v",f.File,tag,a,b)}
   p,e:=v.ReadRange(ctx,a.Header,a.End-a.Header);must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=b.SHA||!bytes.Equal(p,raw[a.Header:a.End]){t.Fatal("exact raw element")}}
  for i,a:=range l.Meta{check(a,f.Meta[i],true)}
  if f.Status=="deflated dataset opaque"{if !l.Opaque||len(l.Elements)!=0||l.Pixel!=nil{t.Fatal("opaque deflated dataset")};z,e:=v.ReadRange(ctx,l.DataOffset,int64(len(raw))-l.DataOffset);must(e);if !bytes.Equal(z,raw[l.DataOffset:]){t.Fatal("opaque original bytes")};opaque++
  }else{
   if l.Opaque||l.NumberOfFrames!=f.NumberOfFrames||len(l.Elements)!=len(f.Elements){t.Fatal("physical layout",f.File)}
   for i,a:=range l.Elements{check(a,f.Elements[i],false);elems++}
   if f.Pixel==nil{if l.Pixel!=nil{t.Fatal("unexpected pixel")}}else{
    p:=f.Pixel;if l.Pixel==nil||l.Pixel.Value!=p.Offset||l.Pixel.Declared!=p.Declared||l.Pixel.End!=p.End||len(l.Fragments)!=len(p.Fragments)||len(l.Frames)!=len(p.Frames){t.Fatal("pixel layout",f.File)}
    end:=p.End;if p.Declared==0xffffffff{end-=8};b,e:=v.ReadRange(ctx,p.Offset,end-p.Offset);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=p.RawSHA{t.Fatal("raw pixels")}
    for j,x:=range p.Fragments{g:=l.Fragments[j];if x.Item!=g.Item||x.Offset!=g.Offset||x.Size!=g.Size{t.Fatal("fragment geometry")};b,e:=v.ReadRange(ctx,g.Offset,g.Size);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.SHA{t.Fatal("fragment bytes")};frags++}
    for j,x:=range p.Frames{g:=l.Frames[j];if g.FirstFragment!=x.FragmentStart||g.FragmentCount!=x.FragmentCount||g.Bytes!=x.Bytes{t.Fatal("frame geometry")};b,e:=v.ReadFrame(ctx,j,0,g.Bytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.SHA{t.Fatal("frame exact")}
     n:=min(int64(64),g.Bytes);off:=max(int64(0),g.Bytes/2-10);n=min(n,g.Bytes-off);p,e:=v.ReadFrame(ctx,j,off,n);must(e);if !bytes.Equal(p,b[off:off+n]){t.Fatal("selected frame")};frames++
    }
    if _,e:=v.ReadFrame(ctx,len(l.Frames),0,0);e==nil{t.Fatal("frame bound")}
   }
   verified++
  }
  l2,e:=v.Layout();must(e);if len(l2.Meta)>0{l2.Meta[0].Tag=0;l3,e:=v.Layout();must(e);if l3.Meta[0].Tag==0{t.Fatal("mutable layout")}}
  must(v.Close());if _,e:=v.ReadRange(ctx,0,1);e==nil{t.Fatal("closed")}
 }
 for _,q:=range controls{h:=sha256.Sum256(q.raw);v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),h,int64(len(q.raw)),lim)
  if q.opaque{must(e);l,e:=v.Layout();must(e);if !l.Opaque||l.Pixel!=nil{t.Fatal("unknown opaque")};must(v.Close())}else{if e==nil||v!=nil{t.Fatal("accepted malformed source",q.path)}}
 }
 raw:=data[bot.File];h:=sha256.Sum256(raw);wrong:=h;wrong[0]^=1
 if v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,"/"+bot.File,root.Commitment(),wrong,int64(len(raw)),lim);e==nil||v!=nil{t.Fatal("source identity")}
 wrong=root.Commitment();wrong[0]^=1;if v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,"/"+bot.File,wrong,h,int64(len(raw)),lim);e==nil||v!=nil{t.Fatal("root identity")}
 for _,small:=range []DICOMPhysicalLimits{{SourceBytes:lim.SourceBytes,ReadBytes:lim.ReadBytes,MetadataBytes:1,Elements:lim.Elements,Fragments:lim.Fragments,Depth:lim.Depth},{SourceBytes:lim.SourceBytes,ReadBytes:lim.ReadBytes,MetadataBytes:lim.MetadataBytes,Elements:1,Fragments:lim.Fragments,Depth:lim.Depth},{SourceBytes:lim.SourceBytes,ReadBytes:lim.ReadBytes,MetadataBytes:lim.MetadataBytes,Elements:lim.Elements,Fragments:1,Depth:lim.Depth}}{if v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,"/"+bot.File,root.Commitment(),h,int64(len(raw)),small);e==nil||v!=nil{t.Fatal("budget")}}
 if verified!=29||refused!=5||opaque!=1||frags!=41||frames!=26{t.Fatal("inventory",verified,refused,opaque,elems,frags,frames)}
 t.Logf("actual DICOM verified=%d refused=%d opaque=%d top-level=%d fragments=%d exact encoded frames=%d",verified,refused,opaque,elems,frags,frames)
}
