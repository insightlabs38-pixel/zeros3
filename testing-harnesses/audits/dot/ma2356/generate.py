from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('''func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {
	var b packBlocks''','''type ma2356TableScratch struct {
 lens [16]uint32
 sums [16][32]byte
 offs [16]int
}

var ma2356Mode atomic.Uint32

func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {
 return ma2356Parse(codec,stored,storedLen,logical,nil)
}

func ma2356Parse(codec byte, stored []byte, storedLen int, logical uint32, scratch *ma2356TableScratch) (packBlocks, error) {
	var b packBlocks''')
repl('''b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)''','''if scratch!=nil&&n<=len(scratch.lens) {
 b.lens,b.sums,b.offs=scratch.lens[:n:n],scratch.sums[:n:n],scratch.offs[:n:n]
 }else{
 b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)
 }''')
a=s.index('func (st *packState) remoteSpanRange(');z=s.index('// remotePlan collects',a);q=s[a:z]
before='blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)'
assert q.count(before)==2
l,r=q.split(before,1);middle,right=r.split(before,1)
plan='''var scratch *ma2356TableScratch
  if m:=ma2356Mode.Load();m==1||m==5{scratch=&ma2356TableScratch{}}
  blk,err:=ma2356Parse(loc.codec,e.data,int(loc.stored),loc.logical,scratch)'''
read='''var scratch *ma2356TableScratch
  if m:=ma2356Mode.Load();m==3||m==5{scratch=&ma2356TableScratch{}}
  blk,err:=ma2356Parse(loc.codec,e.data,int(loc.stored),loc.logical,scratch)'''
p.write_text(s[:a]+l+plan+middle+read+right+s[z:])
