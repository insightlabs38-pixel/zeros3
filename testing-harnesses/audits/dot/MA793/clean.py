from pathlib import Path
import sys
screen,base,path=map(Path,sys.argv[1:])
s=screen.read_text()
s=s.replace('ma793ParseSized','repZSParseWithBuffer')
s=s.replace('ma793Frame','repSSanalyzeZstdFrameMode')
s=s.replace('ma793Read','repSSdecodeZstdReadBlock')
s=s.replace('var ma793Mode int\nvar ma793Used atomic.Int64\n\n','')
old='''		buf := 1 << 20
		if ma793Mode == 2 {
			buf = max(512, len(payload[k:]))
		}'''
assert s.count(old)==1;s=s.replace(old,'		buf := max(512, len(payload[k:]))')
s=s.replace('			ma793Used.Add(1)\n','')
old='''		if ma793Mode != 0 {
			d, e := repSSdecodeZstdReadBlock(b.Payload, lim)
			return d, nil, e
		}
		d, _, e := repSSanalyzeZstdBlock(b.Payload, lim)
		return d, nil, e'''
new='''		d, e := repSSdecodeZstdReadBlock(b.Payload, lim)
		return d, nil, e'''
assert s.count(old)==1;s=s.replace(old,new)
b0=base.read_text()
def cut(c,a,b):
 i=c.index(a);j=c.index(b,i+len(a));return c[i:j]
for a,b in [('func hcLz4z3DecodeH(','func hcLz4z3_extLen('),('func repSSdecodeLZ4Block(','func repSSreplayLZ4Block(')]:
 current=cut(s,a,b)
 want=cut(b0,a,b)
 s=s.replace(current,want,1)
s=s.replace('var ma787PayloadOnly bool\n\n','')
assert not any(k in s for k in ('ma793Mode','ma793Used','ma787PayloadOnly','ma784DecodeMode'))
path.write_text(s)
