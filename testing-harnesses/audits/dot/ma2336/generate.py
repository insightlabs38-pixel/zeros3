from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2333'/'generate.py'),str(p)],check=True)
s=p.read_text()
old='''var scratch ma2333BlockScratch
  blk, err := parsePackBlocksScratch(loc.codec,e.data,int(loc.stored),loc.logical,&scratch,int(ma2333Cutover.Load()))'''
assert s.count(old)==2
s=s.replace(old,'blk,err:=ma2336Parse(loc.codec,e.data,int(loc.stored),loc.logical,int(ma2333Cutover.Load()))')
old='func parsePackBlocksScratch('
assert s.count(old)==1
s=s.replace(old,'''// Check only whether scratch is useful; parsePackBlocksScratch still checks
// every field, bound and length. Controls and oversized tables allocate no scratch.
func ma2336Parse(codec byte, stored []byte, storedLen int, logical uint32, lim int)(packBlocks,error) {
 if lim>0 && len(stored)>=packBlockHeader && int(binary.LittleEndian.Uint16(stored[2:4]))<=min(lim,8) {
  var scratch ma2333BlockScratch
  return parsePackBlocksScratch(codec,stored,storedLen,logical,&scratch,lim)
 }
 return parsePackBlocksCodec(codec,stored,storedLen,logical)
}

'''+old)
p.write_text(s)
