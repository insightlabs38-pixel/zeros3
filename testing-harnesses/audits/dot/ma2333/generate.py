from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2328'/'generate.py'),str(p)],check=True)
s=p.read_text()
sig='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert s.count(sig)==1
s=s.replace(sig,'''var ma2333Cutover atomic.Int32

type ma2333BlockScratch struct {
 lens [8]uint32
 sums [8][32]byte
 offs [8]int
}

'''+sig+'''
 return parsePackBlocksScratch(codec,stored,storedLen,logical,nil,0)
}
func parsePackBlocksScratch(codec byte, stored []byte, storedLen int, logical uint32, scratch *ma2333BlockScratch,maxN int)(packBlocks,error) {''')
old='b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
assert s.count(old)==1
s=s.replace(old,'''if scratch!=nil&&n<=maxN&&n<=len(scratch.lens){
 b.lens,b.sums,b.offs=scratch.lens[:n:n],scratch.sums[:n:n],scratch.offs[:n:n]
 }else{'''+old+'}')
a=s.index('func (st *packState) remoteSpanRange(')
z=s.index('// remotePlan collects',a)
q=s[a:z]
old='blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)'
assert q.count(old)==2
q=q.replace(old,'''var scratch ma2333BlockScratch
  blk, err := parsePackBlocksScratch(loc.codec,e.data,int(loc.stored),loc.logical,&scratch,int(ma2333Cutover.Load()))''')
p.write_text(s[:a]+q+s[z:])
