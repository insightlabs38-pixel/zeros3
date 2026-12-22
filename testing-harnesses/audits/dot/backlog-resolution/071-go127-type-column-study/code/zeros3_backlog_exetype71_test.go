package main
import (
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "debug/buildinfo"
 "debug/elf"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
 "time"
)

type ex71Version struct {
 name string
 old, inplace, zero []byte
 inMeta, zeroMeta []byte
}
func ex71Flate(b []byte)[]byte{var out bytes.Buffer;w,e:=flate.NewWriter(&out,packDeflateLevel);if e!=nil{panic(e)};if _,e=w.Write(b);e!=nil{panic(e)};if e=w.Close();e!=nil{panic(e)};return out.Bytes()}

func ex71Locations(t *testing.T,raw []byte,f *elf.File)([]int,int,int){
 t.Helper();r:=f.Section(".go.type");if r==nil{r=f.Section(".rodata")};l:=f.Section(".typelink")
 if r==nil||f.Class!=elf.ELFCLASS64||f.Data!=elf.ELFDATA2LSB{t.Fatal("unsupported ELF Go type layout")}
 syms,e:=f.Symbols();if e!=nil{t.Fatal(e)}
 var types,etypes,module uint64
 for _,s:=range syms{switch s.Name{case "runtime.types":types=s.Value;case "runtime.etypes":etypes=s.Value;case "runtime.firstmoduledata":module=s.Value}}
 if types<r.Addr||etypes<=types||etypes>r.Addr+r.Size{t.Fatalf("runtime types bounds absent %x %x type section=%x+%x",types,etypes,r.Addr,r.Size)}
 start:=int(r.Offset+types-r.Addr);size:=int(etypes-types);buf:=raw[start:start+size]
 var offsets []int
 if l!=nil{
  links,e:=l.Data();if e!=nil||len(links)%4!=0{t.Fatal("type link table unavailable")}
  for p:=0;p<len(links);p+=4{offsets=append(offsets,int(int32(binary.LittleEndian.Uint32(links[p:]))))}
 }else{
  // Go 1.27 packs descriptors consecutively in .go.type, no .typelink.
  // firstmoduledata offsets are validated against the ELF type symbols.
  m:=f.Section(".go.module");if m==nil||module<m.Addr||module+320>m.Addr+m.Size{t.Fatal("missing Go 1.27 module metadata")}
  at:=int(m.Offset+module-m.Addr);if binary.LittleEndian.Uint64(raw[at+296:])!=types||binary.LittleEndian.Uint64(raw[at+312:])!=etypes{t.Fatal("module type descriptor bounds differ from symbols")}
  desc:=int(binary.LittleEndian.Uint64(raw[at+304:]));if desc<48||desc>size{t.Fatal("descriptor length")}
  for off:=8;off<desc;{
   if off+48>desc||off%8!=0{t.Fatal("descriptor header")}
   h:=buf[off:];kind:=h[23];base,add:=48,0
   switch kind{
   case 17:base=72
   case 18:base=64
   case 19:base=56;if off+base>desc{t.Fatal("func desc")};add=8*(int(binary.LittleEndian.Uint16(h[48:]))+int(binary.LittleEndian.Uint16(h[50:])&0x7fff))
   case 20,25:base=80;if off+base>desc{t.Fatal("list desc")};n,c:=binary.LittleEndian.Uint64(h[64:]),binary.LittleEndian.Uint64(h[72:]);if n!=c||n>uint64(desc/8){t.Fatal("descriptor list size")};if kind==20{add=int(n)*8}else{add=int(n)*24}
   case 21:base=136
   case 22,23:base=56
   case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,24,26:
   default:t.Fatalf("unknown descriptor kind %d at %d",kind,off)
   }
   if off+base>desc||add>desc-off-base{t.Fatal("descriptor size")}
   sz:=base+add
   if h[20]&1!=0{if off+base+16>desc{t.Fatal("uncommon header")};mc,xc:=int(binary.LittleEndian.Uint16(h[base+4:])),int(binary.LittleEndian.Uint16(h[base+6:]));if xc>mc{t.Fatal("method counts")};sz+=16+mc*16}
   if sz>desc-off{t.Fatal("descriptor end")}
   offsets=append(offsets,off);off+=sz
   if off==desc{break};off=(off+7)&^7
   if off>=desc{t.Fatal("descriptor padding mismatch")}
  }
  t.Logf("Go 1.27 contiguous descriptors=%d descriptor bytes=%d type section=%s",len(offsets),desc,r.Name)
 }
 var pos []int;rejected:=0
 pow2:=func(v byte)bool{return v>0&&v<=16&&v&(v-1)==0}
 for _,off:=range offsets{
  if off<0||off+48>len(buf)||off%8!=0{rejected++;continue}
  hdr:=buf[off:off+48];sz:=binary.LittleEndian.Uint64(hdr);ptr:=binary.LittleEndian.Uint64(hdr[8:]);kind:=hdr[23]&31
  no:=int(int32(binary.LittleEndian.Uint32(hdr[40:])));pto:=int(int32(binary.LittleEndian.Uint32(hdr[44:])))
  if ptr>sz||kind==0||kind>26||!pow2(hdr[21])||!pow2(hdr[22])||no<0||no+2>len(buf)||pto<0||pto!=0&&(pto+48>len(buf)||pto%8!=0){rejected++;continue}
  name:=buf[no:];n,k:=binary.Uvarint(name[1:]);if name[0]&^byte(15)!=0||k<=0||n==0||n>uint64(len(name)-1-k){rejected++;continue}
  pos=append(pos,start+off+40-int(r.Offset))
 }
 slices.Sort(pos);pos=slices.Compact(pos)
 for i:=1;i<len(pos);i++{if pos[i]-pos[i-1]<8{t.Fatal("overlapping type fields")}}
 if len(pos)==0{t.Fatal("no validated static type link headers")}
 t.Logf("typelinks=%d validated=%d rejected=%d region=%d typebytes=%d",len(offsets),len(pos),rejected,r.Size,size)
 return pos,int(r.Offset),int(r.Size)
}

func ex71Transform(t *testing.T,name string,raw []byte)ex71Version{
 t.Helper()
 info,e:=buildinfo.Read(bytes.NewReader(raw));if e!=nil||!strings.HasPrefix(info.GoVersion,"go1.27"){t.Fatalf("expected pinned ABI Go1.27: %v %v",info,e)}
 f,e:=elf.NewFile(bytes.NewReader(raw));if e!=nil{t.Fatal(e)};defer f.Close()
 positions,off,n:=ex71Locations(t,raw,f)
 im,e:=exeParse(raw);if e!=nil{t.Fatal(e)};canon:=bytes.Clone(raw);tables,e:=exeNormalize(canon,im);if e!=nil{t.Fatal(e)}
 // Independent known native executable reconstruction verifies all bytes first.
 ut:=exeUnitTable(im.units);body:=bytes.NewReader(append(bytes.Clone(canon),ut...));var out bytes.Buffer;prevOff:=int64(0)
 for i,r:=range tables.regions{if r.off>prevOff{out.Write(canon[prevOff:r.off])};if e:=tables.readRegion(i,body,0,r.size,&out);e!=nil{t.Fatal(e)};prevOff=r.off+r.size}
 out.Write(canon[prevOff:]);if !bytes.Equal(out.Bytes(),raw){t.Fatal("native normalization did not reconstruct")}
 old:=bytes.Clone(canon[off:off+n]);in:=bytes.Clone(old);zero:=bytes.Clone(old)
 // Explicit sparse offset columns and per-64KiB previous-value checkpoints charged conservatively.
 loc:=binary.AppendUvarint(nil,uint64(len(positions)));var prevPos int
 val:=[2][]byte{};var prev [2]uint32
 var ck []byte;block:=-1;changed:=0
 for _,pos:=range positions{
  loc=binary.AppendUvarint(loc,uint64(pos-prevPos));prevPos=pos
  if pos/(64<<10)!=block{block=pos/(64<<10);ck=binary.AppendUvarint(ck,uint64(block));ck=binary.LittleEndian.AppendUint32(ck,prev[0]);ck=binary.LittleEndian.AppendUint32(ck,prev[1])}
  for j:=0;j<2;j++{at:=pos+j*4;v:=binary.LittleEndian.Uint32(old[at:]);if prev[j]==0xffffffff{t.Fatal("unsupported preceding sentinel")};x:=exePclnEnc(v,prev[j]);if x!=v{changed++};binary.LittleEndian.PutUint32(in[at:],x);clear(zero[at:at+4]);val[j]=binary.AppendVarint(val[j],int64(v)-int64(prev[j]));prev[j]=v}
 }
 // Reconstruct both from the serialized explicit positions and column streams, independently.
 restore:=func(data []byte,zeroForm bool)[]byte{
  b:=bytes.Clone(data);count,k:=binary.Uvarint(loc);if k<=0||int(count)!=len(positions){t.Fatal("location count")};l:=loc[k:];var p uint64
  prev=[2]uint32{};vs:=val
  for range count{d,k:=binary.Uvarint(l);if k<=0{t.Fatal("position varint")};l=l[k:];p+=d
   for j:=0;j<2;j++{at:=int(p)+j*4;if at<0||at+4>len(b){t.Fatal("position")};var v uint32
    if zeroForm{x,k:=binary.Varint(vs[j]);if k<=0{t.Fatal("column varint")};vs[j]=vs[j][k:];v=uint32(int64(prev[j])+x)}else{v=exePclnDec(binary.LittleEndian.Uint32(b[at:]),prev[j])}
    binary.LittleEndian.PutUint32(b[at:],v);prev[j]=v
   }
  }
  if len(l)!=0||zeroForm&&(len(vs[0])!=0||len(vs[1])!=0){t.Fatal("sidecar not fully consumed")};return b
 }
 if !bytes.Equal(restore(in,false),old)||!bytes.Equal(restore(zero,true),old){t.Fatal("type transform differs")}
 inMeta:=ex71Flate(slices.Concat(loc,ck));zeroMeta:=ex71Flate(slices.Concat(binary.AppendUvarint(nil,uint64(len(loc))),loc,binary.AppendUvarint(nil,uint64(len(val[0]))),val[0],val[1]))
 t.Logf("version=%s validated=%d changed=%d old_deflate=%d inplace=%d+%d zero=%d+%d native_metadata=%d",name,len(positions),changed,len(ex71Flate(old)),len(ex71Flate(in)),len(inMeta),len(ex71Flate(zero)),len(zeroMeta),len(tables.marshal()))
 return ex71Version{name,old,in,zero,inMeta,zeroMeta}
}

func ex71Decode(blob,base []byte)([]byte,error){
 h,more,e:=xdParseHeader(blob);if e!=nil||more{return nil,errDelta}
 dict:=func(segs []xdDictSeg)([]byte,error){var d []byte;for _,s:=range segs{d=append(d,base[s.off:s.off+s.n]...)};return d,nil}
 out:=make([]byte,h.size)
 for i,f:=range h.frames{ops,e:=xdDecodeFrameWith(&h,i,blob[f.poff:f.poff+f.plen],dict);if e!=nil{return nil,e};for _,o:=range ops{if o.base<0{copy(out[o.tpos:],o.lit)}else{copy(out[o.tpos:o.tpos+o.n],base[o.off:o.off+o.n]);for k,v:=range o.res{out[o.tpos+int64(k)]+=v}}}}
 if sha256.Sum256(out)!=h.sha{return nil,errDelta};return out,nil
}
func TestBacklogExe71(t *testing.T){
 root:=os.Getenv("ZEROS3_EXE71");if root==""{t.Fatal("missing exact binary panel")}
 names:=[]string{"f6020da0439d4ae0cfb017bd66b943afba88cefd","410606201f1b97f87b007ecedd0cd6629031b185","6a8f18084021014b79f5b379c56c77554baa746e"}
 var v []ex71Version
 for _,name:=range names{p:=filepath.Join(root,name,"zeros3");raw,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};t.Logf("file=%s bytes=%d digest=%x",name,len(raw),sha256.Sum256(raw));v=append(v,ex71Transform(t,name,raw))}
 for i:=1;i<len(v);i++{
  a,b:=v[i-1],v[i]
  for _,arm:=range []struct{name string;a,b,meta []byte}{{"native",a.old,b.old,nil},{"inplace",a.inplace,b.inplace,b.inMeta},{"zero-column",a.zero,b.zero,b.zeroMeta}}{
   at:=time.Now();blob,refs,e:=xdEncode([]xdSrc{{sha256.Sum256(arm.a),arm.a}},arm.b,64<<10);if e!=nil{t.Fatal(e)};elapsed:=time.Since(at)
   got,e:=ex71Decode(blob,arm.a);if e!=nil||!bytes.Equal(got,arm.b){t.Fatalf("%s delta exact: %v",arm.name,e)}
   t.Logf("pair=%s->%s arm=%s body=%d sidecar=%d total=%d refs=%d elapsed=%s",a.name[:8],b.name[:8],arm.name,len(blob),len(arm.meta),len(blob)+len(arm.meta),len(refs),elapsed)
  }
 }
}
var _ io.Reader
var _ = fmt.Sprintf
