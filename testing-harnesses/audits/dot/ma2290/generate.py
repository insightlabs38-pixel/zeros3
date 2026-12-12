from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='func coverPackDict(recs [][]byte, budget int) []byte {'
assert s.count(needle)==1
s=s.replace(needle,'''var ma2290Reuse atomic.Bool

type ma2290Workspace struct { freq, last []uint16 }

func coverPackDict(recs [][]byte, budget int) []byte {
 return ma2290CoverPackDict(recs,budget,nil)
}

func ma2290CoverPackDict(recs [][]byte,budget int,ws *ma2290Workspace) []byte {''')
a=s.index('\tfreq := make([]uint16, 1<<hbits)');b=s.index('\n\tbuf :=',a)
s=s[:a]+''' var freq,last []uint16
 if ws==nil{
  freq,last=make([]uint16,1<<hbits),make([]uint16,1<<hbits)
 }else{
  if len(ws.freq)!=1<<hbits{
   ws.freq,ws.last=make([]uint16,1<<hbits),make([]uint16,1<<hbits)
  }else{
   clear(ws.freq)
   clear(ws.last)
  }
  freq,last=ws.freq,ws.last
 }
'''+s[b:]
needle='type packCompressor struct {'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n ma2290ContextScratch ma2290Workspace')
needle='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert s.count(needle)==1
s=s.replace(needle,'''var ws *ma2290Workspace
 if ma2290Reuse.Load(){ws=&comp.ma2290ContextScratch}
 data:=ma2290CoverPackDict(sample(train, smallContextSample), smallContextBytes, ws)''')
p.write_text(s)
