from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
for x,y in [
    ("len(ri.entries)", "ri.len90()"),
    ("ri.entries[0].data","ri.at90(0).data"),
    ("for i, e := range ri.entries {", "for i := 0; i < ri.len90(); i++ {\n\t\t\te := ri.at90(i)"),
    ("ri.entries[i-1].off", "ri.at90(i-1).off"),
]:
    assert x in s
    s=s.replace(x,y)
b.write_text(s)
