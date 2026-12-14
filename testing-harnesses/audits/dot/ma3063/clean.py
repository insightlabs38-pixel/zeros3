from pathlib import Path
import sys
owner,variant,out,reference=map(Path,sys.argv[1:])
a,s=owner.read_text(),variant.read_text()
x,y=a.index("func xdEncodeFramed("),a.index("// xdRecode ")
stock=a[x:y].replace("func xdEncodeFramed(","func ma3063StockFramed(",1)
reference.write_text('package main\n\nimport "encoding/binary"\n\n'+stock)
edit={
"var ma3058Reserve int\n\n":"",
"reserve := ma3058Reserve != 0 && len(frames) >= 4":"reserve := len(frames) >= 4",
'''		if ma3058Reserve == 1 {
			h = slices.Grow(h, extra)
		} else if cap(h)-len(h) < extra {
			next := make([]byte, len(h), len(h)+extra)
			copy(next, h)
			h = next
		}''':'''		h = slices.Grow(h, extra)'''
}
for a,b in edit.items():
 assert s.count(a)==1,a
 s=s.replace(a,b)
assert "ma3058" not in s
out.write_text(s)
