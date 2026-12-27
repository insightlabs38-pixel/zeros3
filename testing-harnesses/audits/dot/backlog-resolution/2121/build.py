from pathlib import Path
import hashlib,subprocess,tempfile
d=Path(__file__).parent;dep=d.parent/'2110';p=dep/'final/zeros3.go'
assert (dep/'out/qualification.exit').read_text().strip()=='0'
assert (dep/'external-final.exit').read_text().strip()=='0'
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()==(dep/'out/final-engine.txt').read_text().strip()
s=p.read_text();t=s
def r(a,b):
 global t
 assert t.count(a)==1,(a[:100],t.count(a));t=t.replace(a,b,1)
r('\tchecksum bool  // zstd\n\tshard    *arrayShard','\tchecksum bool  // zstd\n\tshuffleSize int // NumCodecs byte-plane filter\n\tshard    *arrayShard')
# Explicit v3 extension names, no silent reinterpretation of unknown codec.
r('case "gzip", "zstd", "crc32c":\n\t\t\tswitch c.Name {','''case "gzip", "zstd", "crc32c", "numcodecs.shuffle", "numcodecs.zlib":
            switch c.Name {
            case "numcodecs.shuffle":
                var conf struct{ElementSize *int `json:"elementsize"`; ID string `json:"id"`}
                if err:=arrayConf(c,&conf);err!=nil{return nil,err}
                if conf.ID!=""&&conf.ID!="shuffle"{return nil,errors.New("numcodecs.shuffle: codec ID mismatch")}
                if conf.ElementSize==nil||*conf.ElementSize<1||int64(*conf.ElementSize)>arrayMaxChunk{return nil,errors.New("numcodecs.shuffle: elementsize")}
                x.shuffleSize=*conf.ElementSize
            case "numcodecs.zlib":
                var conf struct{Level *int `json:"level"`; ID string `json:"id"`}
                if err:=arrayConf(c,&conf);err!=nil{return nil,err}
                if conf.ID!=""&&conf.ID!="zlib"{return nil,errors.New("numcodecs.zlib: codec ID mismatch")}
                x.level=1
                if conf.Level!=nil{x.level=*conf.Level}
                if x.level<flate.DefaultCompression||x.level>flate.BestCompression{return nil,errors.New("numcodecs.zlib: level")}''')
r('case "gzip", "zlib":\n\t\tconf["level"] = c.level','''case "gzip", "zlib","numcodecs.zlib":
        conf["level"] = c.level
    case "shuffle","numcodecs.shuffle":
        conf["elementsize"]=c.shuffleSize''')
a=t.index('func (ch *arrayChain) encodeBytes(');b=t.index('// decodeBytes undoes',a);f=t[a:b]
assert f.count('case "zlib":')==1
f=f.replace('case "zlib":','''case "shuffle","numcodecs.shuffle":
            var err error
            b,err=arrayShuffleBytes(b,c.shuffleSize,false);if err!=nil{return nil,err}
        case "zlib","numcodecs.zlib":''')
t=t[:a]+f+t[b:]
a=t.index('func (ch *arrayChain) decodeBytes(');b=t.index('// decode turns',a);f=t[a:b];assert f.count('case "zlib":')==1
f=f.replace('case "zlib":','''case "shuffle","numcodecs.shuffle":
            var err error
            b,err=arrayShuffleBytes(b,c.shuffleSize,true);if err!=nil{return nil,err}
        case "zlib","numcodecs.zlib":''');t=t[:a]+f+t[b:]
anchor='// decode turns the bytes of a chunk (not a shard) into elements in C order, little endian.'
r(anchor,'''// NumCodecs Shuffle transposes full byte-sized element planes and
// requires an integral element count. The unit need not equal dtype size.
func arrayShuffleBytes(b []byte,unit int,inverse bool)([]byte,error){
 if unit<1||len(b)%unit!=0{return nil,fmt.Errorf("%w: shuffle element size",errArrayDamaged)}
 if unit==1||len(b)==0{return b,nil}
 n:=len(b)/unit;out:=make([]byte,len(b))
 if inverse{for i:=0;i<n;i++{for j:=0;j<unit;j++{out[i*unit+j]=b[j*n+i]}}}else{for i:=0;i<n;i++{for j:=0;j<unit;j++{out[j*n+i]=b[i*unit+j]}}}
 return out,nil
}

'''+anchor)
# v2 legacy context exact source code after gofmt. Move known filter parsing
# after byte-chain construction and parse compressor through shared helper.
a=t.index('func (n *arrayNode) understandV2() string {');b=t.index('// arrayLenient says',a);f=t[a:b]
start=f.index('\tif raw := n.doc["filters"];');end=f.index('\tif n.fill',start)
f=f[:start]+f[end:]
start=f.index('\traw := n.doc["compressor"]');end=f.index('\tn.chain = c',start)
f=f[:start]+'''    if raw:=n.doc["filters"];len(raw)>0&&string(raw)!="null" {
        var filters []json.RawMessage
        if json.Unmarshal(raw,&filters)!=nil{return "v2 filters"}
        for _,v:=range filters{codec,why:=arrayV2BytesCodec(v,true);if why!=""{return why};c.bb=append(c.bb,codec)}
    }
    raw:=n.doc["compressor"]
    if len(raw)==0{return "v2 compressor is missing"}
    if string(raw)!="null"{codec,why:=arrayV2BytesCodec(raw,false);if why!=""{return why};c.bb=append(c.bb,codec)}
'''+f[end:]
f+='''// Known NumCodecs bytes filters and compressors compose in declared order.
func arrayV2BytesCodec(raw json.RawMessage,filter bool)(codec arrayCodec,why string){
 var fields map[string]json.RawMessage
 var id string
 if json.Unmarshal(raw,&fields)!=nil||json.Unmarshal(fields["id"],&id)!=nil{return codec,"v2 codec"}
 codec.name=id
 for k:=range fields{if k!="id"&&!(id=="shuffle"&&k=="elementsize")&&!(id!="shuffle"&&k=="level")&&!(id=="zstd"&&k=="checksum"){return codec,"v2 codec extension"}}
 switch id{
 case "shuffle":
  if !filter{return codec,"v2 shuffle is a filter"}
  codec.shuffleSize=4
  if v:=fields["elementsize"];len(v)>0&&json.Unmarshal(v,&codec.shuffleSize)!=nil{return codec,"v2 shuffle elementsize"}
  if codec.shuffleSize<1||int64(codec.shuffleSize)>arrayMaxChunk{return codec,"v2 shuffle elementsize"}
 case "gzip","zlib":
  codec.level=flate.DefaultCompression
  if v:=fields["level"];len(v)>0&&(json.Unmarshal(v,&codec.level)!=nil||codec.level<flate.DefaultCompression||codec.level>flate.BestCompression){return codec,"v2 compression level"}
 case "zstd":
  codec.level=3
  if v:=fields["level"];len(v)>0&&json.Unmarshal(v,&codec.level)!=nil{return codec,"v2 compression level"}
  if v:=fields["checksum"];len(v)>0&&json.Unmarshal(v,&codec.checksum)!=nil{return codec,"v2 checksum"}
 default:return codec,"v2 codec "+id
 }
 return codec,""
}

'''
t=t[:a]+f+t[b:]
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(t);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go',str(p),'--label','b/zeros3.go',str(q)],capture_output=True);assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
