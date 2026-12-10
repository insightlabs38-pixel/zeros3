from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func gf2IndexSourceRange(')
b=s.index('type gf2NativePatch',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('''	for start := lo; start+8 < hi; start += cfg.stride {
		for shift := 0; shift < cfg.alignments; shift++ {
			bit := start*8 + shift
			key := gf2Word(base, bit)''','''
 mode:=ma1008Mode.Load()
 for start:=lo;start+8<hi;start+=cfg.stride{
  var w,after uint64
  batched:=mode&1!=0&&cfg.alignments<=8
  if batched{w=binary.LittleEndian.Uint64(base[start:]);after=uint64(base[start+8])}
  for shift:=0;shift<cfg.alignments;shift++{
   bit:=start*8+shift
   var key uint64
   if batched {
    key=w
    if shift!=0{key=key>>uint(shift)|after<<uint(64-shift)}
   }else{key=gf2Word(base,bit)}
''')
edit('''	for at+8 <= n && gf2Word(base, bit+8*at) == binary.LittleEndian.Uint64(target[at:]) {
		at += 8
	}''','''
 if ma1008Mode.Load()&4!=0{
  off,shift:=bit/8,uint(bit%8)
  for at+8<=n{
   v:=binary.LittleEndian.Uint64(base[off+at:])
   if shift!=0{v=v>>shift|uint64(base[off+at+8])<<(64-shift)}
   x:=v^binary.LittleEndian.Uint64(target[at:])
   if x!=0{return at+bits.TrailingZeros64(x)/8}
   at+=8
  }
 }else{
  for at+8<=n&&gf2Word(base,bit+8*at)==binary.LittleEndian.Uint64(target[at:]){at+=8}
 }''')
edit('''	for at := 0; at+cfg.minimum <= len(target); {''','''mode:=ma1008Mode.Load()
 for at:=0;at+cfg.minimum<=len(target);{''')
edit('''		for _, pos := range hit {
			if pos == 0 {''','''for j,pos:=range hit{
   if pos==0||(mode&2!=0&&j==1&&pos==hit[0]){''')
edit('''		previousSourceEnd, previousOutputEnd = bit+8*n, begin+n''','''
        if mode&8!=0&&len(out)>=len(target)+1{return append([]byte{0},target...),gf2FrameStats{}}
        previousSourceEnd,previousOutputEnd=bit+8*n,begin+n''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
