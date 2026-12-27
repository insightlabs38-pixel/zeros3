import pathlib,hashlib,difflib
p=pathlib.Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890';t=s
def repl(a,b):
 global t
 assert t.count(a)==1,(a[:100],t.count(a));t=t.replace(a,b,1)
repl('\t"compress/gzip"\n','\t"compress/gzip"\n\t"compress/zlib"\n')
repl('''\tv2     bool
\tfill   []byte''','''\tv2     bool // v2 chunk key encoding, including v3 using those keys
\tlegacy bool // actual v2 metadata, not a v3 key encoding
\tattrs  []byte // exact external .zattrs for actual v2
\tfill   []byte''')
at='// arrayLenient says whether an unknown field may be passed over.'
code=r'''// parseArrayV2 interprets a conservative regular numeric subset of the
// actual Zarr v2 format. The original metadata remains byte-for-byte intact.
func parseArrayV2(p string, b, attrs []byte, group bool) (*arrayNode, error) {
 n := &arrayNode{path:p, raw:b, attrs:attrs, group:group, legacy:true, v2:true, sep:"."}
 if len(b)>arrayMaxMeta || len(attrs)>arrayMaxMeta { return nil,arrayErr("%s: v2 metadata too large",p) }
 if json.Unmarshal(b,&n.doc)!=nil || n.doc==nil { return nil,arrayErr("%s: invalid v2 metadata",p) }
 var format int
 if json.Unmarshal(n.doc["zarr_format"],&format)!=nil || format!=2 { n.opaque="v2 metadata version";return n,nil }
 if group {
  if len(n.doc)!=1 { n.opaque="v2 group extensions" }
  if len(attrs)>0 { var a map[string]json.RawMessage; if json.Unmarshal(attrs,&a)!=nil || a==nil {n.opaque="v2 attributes"} else {n.doc["attributes"]=attrs} }
  return n,nil
 }
 n.opaque=n.understandV2()
 return n,nil
}

func (n *arrayNode) understandV2() string {
 for k:=range n.doc {if !slices.Contains([]string{"zarr_format","shape","chunks","dtype","compressor","fill_value","order","filters","dimension_separator"},k){return fmt.Sprintf("v2 field %q",k)}}
 if json.Unmarshal(n.doc["shape"],&n.shape)!=nil || n.shape==nil || len(n.shape)>arrayMaxDims || json.Unmarshal(n.doc["chunks"],&n.chunk)!=nil || n.chunk==nil || len(n.chunk)!=len(n.shape){return "v2 shape or chunks"}
 for i,v:=range n.shape{if v<0 || n.chunk[i]<=0{return "v2 shape or chunks"}}
 var dt string
 if json.Unmarshal(n.doc["dtype"],&dt)!=nil || len(dt)<3 || !strings.ContainsRune("<>|",rune(dt[0])) {return "v2 dtype extension"}
 width,err:=strconv.Atoi(dt[2:]); if err!=nil || dt[2:]!=strconv.Itoa(width){return "v2 dtype width"}
 var name string
 switch dt[1] {
 case 'b': if width==1 {name="bool"}
 case 'i': if slices.Contains([]int{1,2,4,8},width){name=fmt.Sprintf("int%d",8*width)}
 case 'u': if slices.Contains([]int{1,2,4,8},width){name=fmt.Sprintf("uint%d",8*width)}
 case 'f': if slices.Contains([]int{2,4,8},width){name=fmt.Sprintf("float%d",8*width)}
 case 'c': if slices.Contains([]int{8,16},width){name=fmt.Sprintf("complex%d",8*width)}
 }
 if name=="" || dt[0]=='|' && width!=1{return "v2 dtype extension or endian"}
 dtype,err:=parseArrayDType(json.RawMessage(strconv.Quote(name)));if err!=nil{return err.Error()};n.dtype=dtype
 if arrayProd(n.chunk)*int64(dtype.size)>arrayMaxChunk{return "v2 chunk size"}
 if raw:=n.doc["dimension_separator"];len(raw)>0{if json.Unmarshal(raw,&n.sep)!=nil||n.sep!="."&&n.sep!="/"{return "v2 dimension separator"}}
 if raw:=n.doc["filters"];len(raw)>0 && string(raw)!="null"{var filters []json.RawMessage;if json.Unmarshal(raw,&filters)!=nil || len(filters)!=0{return "v2 filters"}}
 if n.fill,err=parseArrayFill(n.doc["fill_value"],dtype);err!=nil{return err.Error()}
 c:=&arrayChain{ab:arrayCodec{name:"bytes",big:dt[0]=='>'}}
 var order string
 if json.Unmarshal(n.doc["order"],&order)!=nil||order!="C"&&order!="F"{return "v2 order"}
 if order=="F" && len(n.shape)>1{perm:=make([]int,len(n.shape));for i:=range perm{perm[i]=len(perm)-1-i};c.aa=[]arrayCodec{{name:"transpose",order:perm}}}
 raw:=n.doc["compressor"]
 if len(raw)==0{return "v2 compressor is missing"}
 if string(raw)!="null"{
  var fields map[string]json.RawMessage
  var id string
  if json.Unmarshal(raw,&fields)!=nil || json.Unmarshal(fields["id"],&id)!=nil{return "v2 compressor"}
  codec:=arrayCodec{name:id}
  for k:=range fields{if k!="id"&&k!="level"&&!(id=="zstd"&&k=="checksum"){return "v2 compressor extension"}}
  switch id {
  case "gzip","zlib":
   codec.level=flate.DefaultCompression
   if v:=fields["level"];len(v)>0 && (json.Unmarshal(v,&codec.level)!=nil||codec.level<flate.DefaultCompression||codec.level>flate.BestCompression){return "v2 compression level"}
  case "zstd":
   codec.level=3
   if v:=fields["level"];len(v)>0 && json.Unmarshal(v,&codec.level)!=nil{return "v2 compression level"}
   if v:=fields["checksum"];len(v)>0 && json.Unmarshal(v,&codec.checksum)!=nil{return "v2 checksum"}
  default:return "v2 compressor "+id
  }
  c.bb=[]arrayCodec{codec}
 }
 n.chain=c
 return ""
}

'''
repl(at,code+at)
repl('''\tb, err := f.read(path.Join(p, arrayMetaName))
\tif err != nil || b == nil {
\t\treturn nil, err
\t}
\tn, err := parseArrayNode(p, b)
\tif err != nil {
\t\treturn nil, err
\t}''','''\tb, err := f.read(path.Join(p, arrayMetaName))
\tif err != nil { return nil, err }
\tvar n *arrayNode
\tif b != nil {
\t\tn, err = parseArrayNode(p,b)
\t} else {
\t\tvar array, group, attrs []byte
\t\tmeta := func(name string) ([]byte,error) {
\t\t\tsrc,e:=f.open(path.Join(p,name));if e!=nil||src==nil{return nil,e}
\t\t\tif src.size()>arrayMaxMeta{return nil,arrayErr("%s/%s: v2 metadata too large",p,name)}
\t\t\treturn src.readAt(0,src.size())
\t\t}
\t\tif array,err=meta(".zarray");err!=nil{return nil,err}
\t\tif group,err=meta(".zgroup");err!=nil{return nil,err}
\t\tif array==nil&&group==nil{return nil,nil}
\t\tif array!=nil&&group!=nil{return nil,arrayErr("%s: conflicting v2 node metadata",p)}
\t\tif attrs,err=meta(".zattrs");err!=nil{return nil,err}
\t\tn,err=parseArrayV2(p,cmp.Or(array,group),attrs,group!=nil)
\t}
\tif err != nil { return nil,err }'''.replace('cmp.Or(array,group)','func() []byte { if array!=nil{return array};return group }()'))
# internal zlib bytes codec, not a v3 codec registry addition
a=t.index('func (ch *arrayChain) encodeBytes(');b=t.index('// decodeBytes undoes',a)
sub=t[a:b];old='\t\tcase "zstd":\n';assert sub.count(old)==1
sub=sub.replace(old,'''\t\tcase "zlib":
\t\t\tvar buf bytes.Buffer
\t\t\tw,err:=zlib.NewWriterLevel(&buf,c.level);if err!=nil{return nil,err}
\t\t\t_,err=w.Write(b);if err=errors.Join(err,w.Close());err!=nil{return nil,err}
\t\t\tb=buf.Bytes()
'''+old);t=t[:a]+sub+t[b:]
a=t.index('func (ch *arrayChain) decodeBytes(');b=t.index('// decode turns',a);sub=t[a:b]
assert sub.count(old)==1
sub=sub.replace(old,'''\t\tcase "zlib":
\t\t\tsrc:=bytes.NewReader(b)
\t\t\tr,err:=zlib.NewReader(src);if err!=nil{return nil,fmt.Errorf("%w: zlib: %v",errArrayDamaged,err)}
\t\t\tlim:=int64(arrayMaxChunk);if w>=0{lim=w}
\t\t\tout,err:=io.ReadAll(io.LimitReader(r,lim+1));err=errors.Join(err,r.Close())
\t\t\tif err!=nil||int64(len(out))>lim||src.Len()!=0{return nil,fmt.Errorf("%w: zlib: inaccurate length or checksum: %v",errArrayDamaged,err)}
\t\t\tb=out
'''+old);t=t[:a]+sub+t[b:]
repl('''\tcase "gzip":
\t\tconf["level"] = c.level''','''\tcase "gzip","zlib":
\t\tconf["level"] = c.level''')
# ordinary writes preserve existing v2 metadata; metadata-modifying commands
# require format-specific implementation rather than silently generating v3
repl('''\t\t} else if x != nil && !x.group {
\t\t\treturn arrayErr("%q lies inside the array %q", at, q)
\t\t}''','''\t\t} else if x != nil && !x.group {
\t\t\treturn arrayErr("%q lies inside the array %q", at, q)
\t\t} else if x != nil && x.legacy {
\t\t\treturn arrayErr("v3 definitions inside a v2 hierarchy require explicit conversion")
\t\t}''')
repl('''func (p *arrayPlan) layout(a *arrayNode, l *ArrayLayout) error {
\tchunk := a.chunk''','''func (p *arrayPlan) layout(a *arrayNode, l *ArrayLayout) error {
\tif a.legacy{return arrayErr("v2 layout changes require a v2 metadata and consolidation rewrite")}
\tchunk := a.chunk''')
repl('''\tif method == "mean" && (a.dtype.kind''','''\tif a.legacy{return arrayErr("v2 pyramid metadata changes require explicit conversion")}
\tif method == "mean" && (a.dtype.kind''')
repl('''\tif group != nil && !group.group {
\t\treturn arrayErr("%q is an array", g)
\t}''','''\tif group != nil && !group.group {
\t\treturn arrayErr("%q is an array", g)
\t}
\tif group!=nil&&group.legacy{return arrayErr("v2 pyramid metadata changes require explicit conversion")}''')
repl('''\tif at == "" {
\t\treturn arrayErr("the root is removed with its tree")
\t}
\tp.files.remove(at)''','''\tif at == "" {
\t\treturn arrayErr("the root is removed with its tree")
\t}
\tif n.legacy{return arrayErr("v2 node removal requires a v2 metadata and consolidation rewrite")}
\tp.files.remove(at)''')
repl('''Metadata: !bytes.Equal(a.raw, b.raw)''','''Metadata: !bytes.Equal(a.raw, b.raw)||!bytes.Equal(a.attrs,b.attrs)''')
repl('''\t\t\tif !bytes.Equal(a.raw, b.raw) {
\t\t\t\tres.Other''','''\t\t\tif !bytes.Equal(a.raw, b.raw)||!bytes.Equal(a.attrs,b.attrs) {
\t\t\t\tres.Other''')
d=pathlib.Path(__file__).parent;(d/'candidate.go').write_text(t)
