from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func newPackCompressor()');z=s.index('\n// encode returns',a)
s=s[:a]+'''var ma2283Lazy atomic.Bool
var ma2283Writers atomic.Int64

func ma2283NewFlate()*flate.Writer{
 fw,err:=flate.NewWriter(io.Discard,packDeflateLevel)
 if err!=nil{panic(err)}
 ma2283Writers.Add(1)
 return fw
}

func newPackCompressor()*packCompressor{
 if ma2283Lazy.Load(){return &packCompressor{}}
 return &packCompressor{fw:ma2283NewFlate()}
}
'''+s[z:]
needle='c.fw.Reset(&c.out)'
assert s.count(needle)==1
p.write_text(s.replace(needle,'if c.fw==nil{c.fw=ma2283NewFlate()}\n '+needle))
