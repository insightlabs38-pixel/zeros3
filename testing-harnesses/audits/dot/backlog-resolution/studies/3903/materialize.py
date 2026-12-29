from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
code='''// RangeProofTransport is an optional local wire wrapper of an existing exact
// proof, not a new proof format or source commitment. The recipient must
// independently verify the expanded native proof against its trusted root.
const rangeProofTransportHeader=52
var errRangeProofTransportBudget=errors.New("proof transport: byte budget")

type rangeProofTransportLimit struct{b bytes.Buffer;left int64}
func(w *rangeProofTransportLimit)Write(p []byte)(int,error){
 if int64(len(p))>w.left{return 0,errRangeProofTransportBudget}
 n,e:=w.b.Write(p);w.left-=int64(n);return n,e
}

// EncodeRangeProofTransport selects a raw or standard-library zlib BestSpeed
// representation, retaining raw when compression is no smaller. Separate
// maxWire and maxExpanded are explicit budgets; there is no implicit increase
// in the native proof's original verification budget.
func EncodeRangeProofTransport(raw []byte,maxWire,maxExpanded int64)([]byte,error){
 if maxWire<rangeProofTransportHeader||maxWire>int64(math.MaxInt)||maxExpanded<0||maxExpanded>=int64(math.MaxInt)||int64(len(raw))>maxExpanded{return nil,errRangeProofTransportBudget}
 payload,mode:=raw,byte(0)
 room:=maxWire-rangeProofTransportHeader
 // Compression output is bounded by both requested wire capacity and raw
 // length minus one; a failed attempt never retains an oversized result.
 if len(raw)>0{
  sink:=&rangeProofTransportLimit{left:min(room,int64(len(raw))-1)}
  z,e:=zlib.NewWriterLevel(sink,zlib.BestSpeed)
  if e!=nil{return nil,e}
  _,e=z.Write(raw);ce:=z.Close()
  if e==nil{e=ce}
  if e==nil{payload,mode=sink.b.Bytes(),1}else if !errors.Is(e,errRangeProofTransportBudget){return nil,e}
 }
 if int64(len(payload))>room{return nil,errRangeProofTransportBudget}
 sum:=sha256.Sum256(raw)
 b:=append([]byte("ZS3PRTZ1"),mode,0,0,0)
 b=binary.LittleEndian.AppendUint64(b,uint64(len(raw)));b=append(b,sum[:]...);b=append(b,payload...)
 return b,nil
}

// DecodeRangeProofTransport returns the exact native proof bytes. It checks
// compressed/expanded limits and exact original identity; the checksum alone
// is not a trusted root or proof verification.
func DecodeRangeProofTransport(wire []byte,maxWire,maxExpanded int64)([]byte,error){
 if maxWire<rangeProofTransportHeader||maxExpanded<0||maxExpanded>=int64(math.MaxInt)||int64(len(wire))>maxWire{return nil,errRangeProofTransportBudget}
 if len(wire)<rangeProofTransportHeader||string(wire[:8])!="ZS3PRTZ1"||wire[9]|wire[10]|wire[11]!=0{return nil,fmt.Errorf("proof transport: header")}
 n:=binary.LittleEndian.Uint64(wire[12:20]);if n>uint64(maxExpanded){return nil,errRangeProofTransportBudget}
 expected:=[32]byte(wire[20:52]);payload:=wire[52:]
 var out []byte
 switch wire[8]{
 case 0:
  if uint64(len(payload))!=n{return nil,fmt.Errorf("proof transport: expanded length")};out=bytes.Clone(payload)
 case 1:
  // bytes.Reader exposes ByteReader, so trailing bytes are not consumed by
  // the zlib adapter. Read through EOF under the caller's expanded budget.
  input:=bytes.NewReader(payload);r,e:=zlib.NewReader(input);if e!=nil{return nil,e}
  out,e=io.ReadAll(io.LimitReader(r,int64(n)+1));ce:=r.Close()
  if e!=nil{return nil,e};if ce!=nil{return nil,ce}
  if uint64(len(out))!=n||input.Len()!=0{return nil,fmt.Errorf("proof transport: expanded length or trailing bytes")}
 default:return nil,fmt.Errorf("proof transport: encoding")
 }
 if sha256.Sum256(out)!=expected{return nil,fmt.Errorf("proof transport: expanded digest")}
 return out,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+code).encode()).decode().split('package main\n',1)[1]
marker='// FileTreeProofRange is an ordered physical byte-range request for an ordinary file.'
assert old.count(marker)==1 and old.count('\t"compress/gzip"')==1
new=old.replace(marker,part+marker).replace('\t"compress/gzip"','\t"compress/gzip"\n\t"compress/zlib"')
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
