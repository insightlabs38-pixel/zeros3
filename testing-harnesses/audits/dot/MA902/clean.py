from pathlib import Path
import re
base=Path("ma879/pristine/zeros3.go").read_text()
src=Path("ma899/src/zeros3.go").read_text()
i=src.index("func sqliteReadRange(");j=src.index("// encodeSQLite",i);a=src[i:j]
old="end := off + n"
assert a.count(old)==1
a=a.replace(old,old+"\n bodySlice := n<=4096 && rc.pageSize>=16<<10",1)
old="ma899Mode.Load() && n <= 4096 && e.split && lo >= 4"
assert a.count(old)==1
a=a.replace(old,"bodySlice && e.split && lo >= 4",1).replace("ma899BodySide","sqliteSplitBodySlice")
a=re.sub(r"(?m)^\s*ma899Bodies.Add\(1\)\n","\n",a)
assert "ma899" not in a
start=base.index("func sqliteReadRange(");end=base.index("// encodeSQLite",start)
s=base[:start]+a+base[end:]
Path("ma902/source/zeros3.go").write_text(s)
