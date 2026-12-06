from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
before='func (r *repTCReader) uvarint(maxBytes int) (uint64, error) {'
add='''var ma98Var [11]uint64
var ma98Skip [13]uint64
var ma98List [13]uint64
var ma98ListElements [13]uint64

func (r *repTCReader) uvarint(maxBytes int) (uint64, error) {
	start:=r.pos
	defer func(){n:=r.pos-start;if n>=0&&n<=10 {ma98Var[n]++}}()'''
assert s.count(before)==1;s=s.replace(before,add)
before='func (r *repTCReader) Skip(t repTCType) error {'
assert s.count(before)==1;s=s.replace(before,before+'\n\tif t<=12 {ma98Skip[t]++}')
a=s.index('func (r *repTCReader) ListHeader(');b=s.index('// Port source:',a+1)
s=s[:a]+s[a:b].replace('return et, int(n), nil','ma98List[et]++;ma98ListElements[et]+=n\n\treturn et, int(n), nil')+s[b:]
Path(sys.argv[2]).write_text(s)
