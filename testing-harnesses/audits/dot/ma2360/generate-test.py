from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('func TestMA2355OverlapEquivalence(');end=s.index('func TestMA2355DecodeOverlap(',start)
s=s[:start]+s[end:]
s=s.replace('"math/rand/v2"','')
s=s.replace('TestMA2355DecodeOverlap','TestMA2360LiteralTerminalStep').replace('MA2355 row','MA2360 row')
s=s.replace('lzrcDecode,ma2355Doubling16,lzrcDecode,ma2355Doubling32,ma2355Word16','lzrcDecode,ma2360PlainOnly,lzrcDecode,ma2360Both')
a=s.index('   ma2355Count=[8]uint64{}')
b=s.index('   for rep:=range 7{',a)
s=s[:a]+'''   for _,b:=range blocks{
    var m lzrcModel;m.reset()
    mustOK(t,lzrcDecode(buf,0,b.code,&m))
    if !bytes.Equal(buf,b.data){t.Fatal("control altered bytes")}
    for _,f:=range dec{
     var mt lzrcModel;mt.reset()
     mustOK(t,f(buf,0,b.code,&mt))
     if mt!=m||!bytes.Equal(buf,b.data){t.Fatal("decoder state/bytes changed")}
    }
   }
'''+s[b:]
Path(sys.argv[2]).write_text(s)
