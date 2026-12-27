import pathlib,hashlib
p=pathlib.Path(__file__).parent
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2514-src/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='1bdacbdbdb847df08b2acbea9473dc8a9b29e1bd93f903b65f33aad368245698'
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('cfSeen    bool              // the header cut has been discovered','cfSeen    bool              // the header cut has been discovered\n cfVL bool // genuine contiguous variable-length-block frame header')
rep('w.state, w.next, w.cfEnd = pqCFrame, h, end','w.state, w.next, w.cfEnd = pqCFrame, h, end\n w.cfVL = hdr[25] == 0xd3')
rep('cframePhysicalChunk(hdr, w.cfEnd-w.next)','cframePhysicalChunk(hdr, w.cfEnd-w.next,w.cfVL)')
rep('h[25] != 0x12 || h[26] != 0','(h[25] != 0x12 && h[25] != 0xd3) || h[26] != 0')
rep('func cframePhysicalChunk(h []byte, remaining int64) (int64, bool) {\n\tif len(h) < 32 || h[0] != 5 || h[2]&5 != 5 || h[31]&8 != 0 || binary.LittleEndian.Uint32(h[4:8]) == 0 {\n\t\treturn 0, false\n\t}\n\tn := int64(binary.LittleEndian.Uint32(h[12:16]))\n\treturn n, n >= 32 && n <= remaining\n}', '''func cframePhysicalChunk(h []byte, remaining int64, variable bool) (int64, bool) {
 if len(h)<32 || h[2]&5!=5 || h[31]&8!=0 || binary.LittleEndian.Uint32(h[4:8])==0 {return 0,false}
 n:=int64(binary.LittleEndian.Uint32(h[12:16]))
 if n<32 || n>remaining{return 0,false}
 if variable {
  // Only the observed v6 variable-block header. Its blocksize field is a
  // count, not bytes. Each block needs a table entry and decoded-size prefix;
  // no claim about the logical contents or validation of the whole table.
  count:=int64(binary.LittleEndian.Uint32(h[8:12]))
  if h[0]!=6 || h[30]!=1 || count<=0 || count>(n-32)/8{return 0,false}
 } else if h[0]!=5 {return 0,false}
 return n,true
}''')
(p/'candidate.go.part').write_text(s)
