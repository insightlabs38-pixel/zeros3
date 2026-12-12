from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert s.count(o)==1
s=s.replace(o,'''var ma1726PrivateTable bool
type ma1726Table struct{
	lens [16]uint32
	sums [16][32]byte
	offs [16]int
}
'''+o+'''
	return ma1726Parse(codec,stored,storedLen,logical,nil)
}
func ma1726Parse(codec byte, stored []byte, storedLen int, logical uint32, scratch *ma1726Table) (packBlocks, error) {''')
o='b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
assert s.count(o)==1
s=s.replace(o,'''if scratch!=nil && n<=len(scratch.lens){
		b.lens,b.sums,b.offs=scratch.lens[:n],scratch.sums[:n],scratch.offs[:n]
	}else{
		'''+o+'''
	}''')
o='b, err := parsePackBlocksCodec(loc.codec, head[rh:], int(loc.stored), loc.logical)'
assert s.count(o)==1
s=s.replace(o,'''var inline ma1726Table
	var scratch *ma1726Table
	if ma1726PrivateTable{scratch=&inline}
	b, err := ma1726Parse(loc.codec,head[rh:],int(loc.stored),loc.logical,scratch)''')
p.write_text(s)
