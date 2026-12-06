from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
s=s.replace('type repCLsigp struct {','type repCLsigp struct {\n countOnly bool\n countRefs int',1)
a=s.index('func (s *repCLsigp) typeRef()');z=s.index('\n// Port source:',a)
p=s[a:z];needle='\tif len(s.slots) >= repCLmaxSigSlots {'
assert p.count(needle)==1
p=p.replace(needle,''' if s.countOnly {
  if s.countRefs>=repCLmaxSigSlots{s.bad=true;return}
  s.countRefs++
  return
 }
'''+needle)
s=s[:a]+p+s[z:]
a=s.index('func repCLParseSig(');z=s.index('\n// Port source:',a)
p=s[a:z]
old='func repCLParseSig(kind byte, b []byte, strict bool) (slots []repCLSigSlot, ok bool) {\n\ts := &repCLsigp{b: b, strict: strict}'
assert p.count(old)==1
p=p.replace(old,'''func repCLParseSig(kind byte,b []byte,strict bool)([]repCLSigSlot,bool){
 slots,_,ok:=repCLparseSigMode(kind,b,strict,false)
 return slots,ok
}
func repCLCountSig(kind byte,b []byte,strict bool)(int,bool){
 _,n,ok:=repCLparseSigMode(kind,b,strict,true)
 return n,ok
}
func repCLparseSigMode(kind byte,b []byte,strict,countOnly bool)([]repCLSigSlot,int,bool){
 s:=&repCLsigp{b:b,strict:strict,countOnly:countOnly}''')
p=p.replace('return nil, false','return nil, 0, false').replace('return s.slots, true','return s.slots,s.countRefs,true')
s=s[:a]+p+s[z:]
for name in ('repCLcountCompactSlots','repCLcountCompactSlotsAt'):
 a=s.index('func '+name+'(');z=s.index('\n// Port source:',a)
 p=s[a:z];old='sl, ok := repCLParseSig(marks[i], h[e.DataOff:e.DataOff+e.Len], false)\n\t\t\tif ok && !add(len(sl)) {'
 assert p.count(old)==1
 p=p.replace(old,'n, ok := repCLCountSig(marks[i], h[e.DataOff:e.DataOff+e.Len], false)\n\t\t\tif ok && !add(n) {')
 s=s[:a]+p+s[z:]
Path(dst).write_text(s)
