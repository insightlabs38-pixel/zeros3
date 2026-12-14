from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
sub('var ma2913Mode atomic.Uint32\n\n','')
sub('    mode uint32\n','')
sub('scratch.mode&1!=0 && ','')
sub('scratch.mode&2!=0 && ','')
sub('scratch:=ma2913Scratch{mode:ma2913Mode.Load()}','''var scratch *ma2913Scratch
	if len(seqs)>=2 {
		scratch=&ma2913Scratch{}
	}''')
sub('ma2913OpenGroup(s.agPath(q),q,&scratch)','ma2913OpenGroup(s.agPath(q),q,scratch)')
s=s.replace('ma2913Scratch','agSealScratch').replace('ma2913ReadSeal','agReadSealWithScratch').replace('ma2913OpenGroup','agOpenGroupWithScratch')
assert 'ma2913' not in s
Path(sys.argv[2]).write_text(s)
