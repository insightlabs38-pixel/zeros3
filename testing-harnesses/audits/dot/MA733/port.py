from pathlib import Path
a='// collectHistory lists every retained version'
b='// nsFailed records'
base=Path("df63/zeros3.go").read_text()
d=Path("df62/zeros3.go").read_text()
t=Path("ma730/source/zeros3.go").read_text()
def region(s):return s[s.index(a):s.index(b,s.index(a))]
assert region(base)==region(d)
part=region(t)
assert part.count("ma730Mode")==2
part=part.replace("ma730Mode != 0 && ","").replace("if ma730Mode == 2 {","{")
start=part.index('\n\t\t{\n')
end=part.index('\n\t\t}\n',start)
part=part[:start]+"\n"+"\n".join(l[1:] for l in part[start+5:end].splitlines())+part[end+4:]
assert "ma730Mode" not in part and "strings.Cut(row.k" in part
Path("ma733/source/zeros3.go").write_text(base.replace(region(base),part))
