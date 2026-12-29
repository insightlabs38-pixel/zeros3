from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
a=s.index('// ParquetALPVectorLimits bounds');b=len(s)
# Limit all replacements to the existing ALP semantic reader, not unrelated page readers.
x=s[a:b]
def repl(a,b):
 global x
 assert x.count(a)==1,(a,x.count(a))
 x=x.replace(a,b)
repl('one explicit flat, uncompressed DataPageV1','one explicit flat DataPageV1')
repl('counts shared metadata and definitions once, plus exact selected vector','counts shared metadata and definitions once; compressed page payload also once. For uncompressed pages it counts exact selected vector')
repl('MaxFooter, MaxWireRead, MaxPageBytes                                                     int64','MaxFooter, MaxWireRead, MaxPageBytes                                                     int64\n // MaxDecodedPageBytes optionally tightens the existing page byte cap for compressed ALP. Zero inherits MaxPageBytes.\n MaxDecodedPageBytes int64')
repl('PageCRCVerified                     bool','PageCRCVerified                     bool\n // Compressed vector offsets refer to the decoded page, never physical subranges.\n // For uncompressed pages these extension fields are zero and VectorOffset remains physical.\n Compressed bool\n PhysicalPageOffset,PhysicalPageBytes,DecodedPageBytes,DecodedVectorOffset int64')
repl('l.MaxPageValues > repPQMaxPageValues || l.MaxDecodedBytes < 0','l.MaxPageValues > repPQMaxPageValues || l.MaxDecodedBytes < 0 || l.MaxDecodedPageBytes < 0 || l.MaxDecodedPageBytes > l.MaxPageBytes')
repl('c.Codec != 0 || c.NumValues != rg.NumRows','(c.Codec != repPQCodecNone && c.Codec != repPQCodecZstd) || c.NumValues != rg.NumRows')
repl('pg.Enc != 10 || pg.Comp != pg.Uncomp || spec.MaxDef == 1','pg.Enc != 10 || c.Codec==repPQCodecNone && pg.Comp != pg.Uncomp || spec.MaxDef == 1')
repl('start, end := pg.PayloadOff(), pg.End()','start, end := pg.PayloadOff(), pg.End()\n physicalStart,physicalBytes:=start,end-start\n var decoded []byte\n compressed:=c.Codec==repPQCodecZstd')
repl('if n < 0 || off < start || off > end || int64(n) > end-off || int64(n) > rd.left {','if n < 0 || off < start || off > end || int64(n) > end-off {\n return nil,fmt.Errorf("ALP physical or decoded extent")\n }\n if decoded!=nil{return decoded[int(off-start):int(off-start)+n],nil}\n if int64(n) > rd.left {')
repl('if pg.HasCRC {\n\t\th := crc32.NewIEEE()','''if compressed {
  bound:=l.MaxDecodedPageBytes;if bound==0{bound=l.MaxPageBytes}
  want:=int64(pg.Uncomp)
  if want<=0||want>bound||want>int64(math.MaxInt)||physicalBytes<=0||physicalBytes>int64(math.MaxInt){return fail(fmt.Errorf("ALP compressed page budget"))}
  payload,e:=read(start,int(physicalBytes));if e!=nil{return fail(e)}
  if pg.HasCRC&&crc32.ChecksumIEEE(payload)!=uint32(pg.CRC){return fail(fmt.Errorf("ALP page CRC"))}
  lim:=repPQNewCompressor(repPQCodecZstd,repPQLimits{MaxPage:bound}).zstdLimits()
  lim.MaxFrameDecoded,lim.MaxTotalDecoded=want,want
  var plain bytes.Buffer
  if _,e=repZSParse(bytes.NewReader(payload),&plain,io.Discard,repZSOptions{repZSLimits:lim,NoSeqModel:true});e!=nil{return fail(e)}
  if int64(plain.Len())!=want{return fail(fmt.Errorf("ALP compressed decoded length"))}
  decoded=plain.Bytes();start,end=0,want
 } else if pg.HasCRC {
  h := crc32.NewIEEE()''')
# Existing definition/table preflight conditions also used physical rd.left. Once decompressed, only the decoded-page cap applies.
repl('n > uint64(end-at) || n > uint64(rd.left)','n > uint64(end-at) || decoded==nil && n > uint64(rd.left)')

needle=next(v for v in x.splitlines() if v.startswith("\t\tout.Vectors[j] = ParquetALPVectorInfo{"))
repl(needle,needle+"""
  if compressed{v:=&out.Vectors[j];v.Compressed=true;v.PhysicalPageOffset=physicalStart;v.PhysicalPageBytes=physicalBytes;v.DecodedPageBytes=int64(len(decoded));v.DecodedVectorOffset=begin;v.VectorOffset=-1}
""")
# gofmt complete extracted declaration block; keep source comments outside.
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+x).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part.strip('\n')+'\n'+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
