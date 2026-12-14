import sys
from pathlib import Path
source, out = map(Path, sys.argv[1:])
s=source.read_text().replace("func TestMA3147SignedBundleTransport", "func TestMA3170SignedRangeTrace")
marker='\tvar sparse []ma3147Part\n'
if s.count(marker)!=1:
    raise SystemExit('transport source layout changed')
s=s.replace(marker,'''    object:=-1
    prevKey:=""
    var prevEnd int64
    for i,p:=range all{
        if p.side.Key!=prevKey{
            object++
            prevKey=p.side.Key
            prevEnd=0
        }
        lo,hi:=p.side.Offset+packHeaderSize,p.side.Offset+p.side.IndexOffset
        if lo<prevEnd||hi<=lo||hi>p.side.ObjectSize||hi-lo!=int64(len(p.want)){t.Fatal("bad signed source range")}
        prevEnd=hi
        t.Logf("MA3170_RANGE ordinal=%d object=%d start=%d end=%d object_size=%d",i,object,lo,hi,p.side.ObjectSize)
    }
'''+marker)
out.write_text(s)
