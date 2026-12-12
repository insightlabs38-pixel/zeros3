from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (x *xdDictIndex) need(')
b=s.index('func (x *xdDictIndex) blocks(',a)
old=s[a:b]; candidate='''func (x *xdDictIndex) need(f *xdEncFrame) []uint64 {
 if ma2056Mode.Load()&1 == 0 { return x.ma2056StockNeed(f) }
 // The prior loop emitted only the first occurrence of a gram. Subsequent
 // offsets could never qualify; a capped gram also always has nil positions.
 seen:=map[uint64]struct{}{}
 var out []uint64
 for _,r:=range f.lits {
  for p:=r[0];p+xdDictGram<=r[1];p++{
   g:=xdGram(f.prog[p:])
   if len(x.pos[g])==0{continue}
   if _,ok:=seen[g];ok{continue}
   seen[g]=struct{}{}
   out=append(out,g)
  }
 }
 return out
}

'''
s=s[:a]+'var ma2056Mode atomic.Int64\n\n'+candidate+old.replace(') need(',') ma2056StockNeed(',1)+s[b:]
a=s.index('func xdFramePayload(');b=s.index('// xdLZRCRecode',a);r=s[a:b]
q='''		for _, k := range try {
			z := xdDeflateDict(progs[k].prog, dict)'''
assert r.count(q)==1
r=r.replace(q,'''		var w *flate.Writer
		for _, k := range try {
            var z []byte
            if ma2056Mode.Load()&2==0 || len(try)<2 {
               z=xdDeflateDict(progs[k].prog,dict)
            }else{
               var out bytes.Buffer
               if w==nil { w,_=flate.NewWriterDict(&out,6,dict) } else { w.Reset(&out) }
               _,_ = w.Write(progs[k].prog)
               _=w.Close()
               z=out.Bytes()
            }''')
p.write_text(s[:a]+r+s[b:])
