from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('"encoding/hex"\n','').replace('"runtime"','"fmt"\n "strings"\n "sync"').replace('"time"\n','')
s=s.replace('TestMA3844StructuralBreakEven','TestMA3866PackedSourceTrace')
s=s.replace('defer func() { ma3844Mode = 0 }()', 'defer func() { ma3844Mode=0; repFetchObserver=nil; repSourceObserver=nil }()')
idx=s.index('\t\t\tvar sequential')
s=s[:idx]+'''            reach,e:=l.s.reachabilityScan(false,nil)
            mustOK(t,e)
            if !reach.OK(){t.Fatal("live trace fixture reachability")}
            _,e=l.s.compactLive(reach.liveSet(),compactOptions{TargetBytes:1<<20,MinBytes:1})
            mustOK(t,e)
'''+s[idx:]
idx=s.index('\t\t\twork :=')
s=s[:idx]+c.read_text()+'\n        })\n    }\n}\n'
b.write_text(s)
