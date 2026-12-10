from pathlib import Path
p=Path("ma739/source/zeros3.go")
s=p.read_text()
a=s.index("func (g *nsGen) decodeHistory(")
b=s.index("// skipRef",a)
d=s[a:b]
t='out := make([]*historyVersionEntry, 0, n)'
assert d.count(t)==1
d=d.replace(t,t+'''
	var packed []historyVersionEntry
	if ma739Packed && n>=2 && n<=8 {
		packed=make([]historyVersionEntry,n)
	}''')
d=d.replace("for range n {","for i := range n {")
old="v := &historyVersionEntry{}"
assert d.count(old)==1
d=d.replace(old,'''var v *historyVersionEntry
		if packed!=nil { v=&packed[i] } else { v=&historyVersionEntry{} }''')
p.write_text(s[:a]+"var ma739Packed bool\n\n"+d+s[b:])
