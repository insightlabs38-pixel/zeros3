from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
for old,new in [
 ("x.exec(ops, bases, dst, int64(off))","x.execMode(ops, bases, dst, int64(off), kind == \"residual\")"),
 ("x.exec(ops, bb, make([]byte, 4096), 0)","x.execMode(ops, bb, make([]byte, 4096), 0, false)"),
 ("x.exec(ops, bs, dst, off)","x.execMode(ops, bs, dst, off, kind == \"residual\")"),
]:
    assert a.count(old)==1,old
    a=a.replace(old,new)
Path(sys.argv[2]).write_text(a)
