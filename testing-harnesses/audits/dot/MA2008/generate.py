from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func parsePackBlocksCodec(');b=s.index('// decodeBlock',a)
v=s[a:b]
sig='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert v.count(sig)==1
v=v.replace(sig,sig+'''
	return ma2008ParsePackBlocks(codec,stored,storedLen,logical,true)
}

func ma2008ParsePackBlocks(codec byte, stored []byte, storedLen int, logical uint32, keep bool) (packBlocks,error) {''',1)
line='	b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
assert v.count(line)==1;v=v.replace(line,'\tif keep {\n'+line+'\n\t}',1)
line='		b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off'
assert v.count(line)==1;v=v.replace(line,'\t\tif keep {\n'+line+'\n\t\t}',1)
s=s[:a]+v+s[b:]
a=s.index('func ma2005BuildRemoteReadIndex(');b=s.index('func parseRemoteReadIndex(',a)
v=s[a:b].replace('func ma2005BuildRemoteReadIndex(','func ma2008BuildRemoteReadIndex(',1)
old='parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical)'
assert v.count(old)==1
v=v.replace(old,'ma2008ParsePackBlocks(e.codec,tbl,int(e.stored),e.logical,false)')
p.write_text(s[:b]+v+s[b:])
