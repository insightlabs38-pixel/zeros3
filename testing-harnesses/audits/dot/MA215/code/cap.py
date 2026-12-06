from pathlib import Path
p=Path("work/zeros3.go")
s=p.read_text()
x="var lr141Adaptive bool"
assert s.count(x)==1
s=s.replace(x,x+"\nvar ma215Cap bool")
x="page.contents = append(page.contents, listedObject{key: k, entry: entry})"
assert s.count(x)==1
s=s.replace(x,"""if ma215Cap && delimiter == "" && len(page.contents) == 32 && maxKeys >= 96 {
			page.contents = append(make([]listedObject, 0, min(maxKeys, 128)), page.contents...)
		}
		"""+x)
p.write_text(s)
