from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='return s.flushRun() // the staged index (any length) becomes the first run'
assert s.count(x)==1
s=s.replace(x,'''if err:=s.flushRun();err!=nil{return err}
    if cap(s.index)>repIXsortRunRecords {
        // Later file-backed runs never need the much larger memory
        // index that was permitted before the first spill.
        s.index=make([]repIXsortRef,0,min(s.max,repIXsortRunRecords))
    }
    return nil''')
b.write_text(s)
