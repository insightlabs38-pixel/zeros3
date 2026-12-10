from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func splParse(');b=s.index('func splNeedsHard(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('t := &splTable{children: children, raw: int64(len(b))}','''t:=&splTable{children:children,raw:int64(len(b))}
 if ma1027Mode.Load()&2!=0&&n>0&&n<=8192&&n<=int64(len(p)/2){t.segs=make([]splSeg,0,int(n))}''')
edit('table = append(table, b...)','''if ma1027Mode.Load()&1!=0&&nt==1{table=b}else{table=append(table,b...)}''')
edit('''func splWrite(c *repCall, s *splSeg, d io.ReaderAt, a, b int64, w io.Writer) error {
	switch s.kind {
	case splCopy:
		buf := make([]byte, min(b-a, 1<<20))''','''
func splWrite(c *repCall,s *splSeg,d io.ReaderAt,a,b int64,w io.Writer)error{
 return ma1027Write(c,s,d,a,b,w,nil)
}
func ma1027Write(c *repCall,s *splSeg,d io.ReaderAt,a,b int64,w io.Writer,scratch *[]byte)error{
 switch s.kind{
 case splCopy:
  size:=int(min(b-a,1<<20))
  var buf []byte
  if scratch!=nil&&ma1027Mode.Load()&4!=0{
   if cap(*scratch)<size{*scratch=make([]byte,size)}
   buf=(*scratch)[:size]
  }else{buf=make([]byte,size)}''')
o='window := splBodyWindow{src: d, size: t.plain}'
assert r.count(o)==2
r=r.replace(o,'var scratch []byte\n '+o)
edit('splWrite(c, s, body, s.out, s.out+s.outLen, c.W)','ma1027Write(c,s,body,s.out,s.out+s.outLen,c.W,&scratch)')
edit('splWrite(c, s, body, max(off, s.out), min(end, s.out+s.outLen), w)','ma1027Write(c,s,body,max(off,s.out),min(end,s.out+s.outLen),w,&scratch)')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
