from pathlib import Path
s=Path("ma754/source/zeros3.go").read_text()
a=s.index("func decodeMetadataPage(")
b=s.index("const (\n\tmetadataArchiveName",a)
p=s[a:b]
old='\t\tkey := append(bytes.Clone(last[:shared]), r.take(suffix)...)'
assert p.count(old)==1
p=p.replace(old,'''		var key []byte
		if ma761Copy{
			tail:=r.take(suffix)
			key=make([]byte,shared+suffix)
			copy(key[:shared],last[:shared])
			copy(key[shared:],tail)
		}else{
			key=append(bytes.Clone(last[:shared]),r.take(suffix)...)
		}''')
Path("ma761/source/zeros3.go").write_text(s[:a]+"var ma761Copy bool\n\n"+p+s[b:])
x=Path("ma753/source/ma753_test.go").read_text()
a=x.index("func TestMA753PortableDigest")
b=x.index("func TestMA753NativeScanSnapshots")
x=(x[:a]+x[b:]).replace("MA753","MA761").replace("ma753DigestOnly","ma761Copy")
old="for _, paged := range []bool{false, true} {"
assert x.count(old)==1
x=x.replace(old,'''for _,f:=range []struct {paged bool; keys string}{{false,"real"},{true,"short"},{true,"real"},{true,"long"}} {
		paged:=f.paged''')
old='_, e = w.PutObject("b", names[3*i], p1cBody(i, 112), "application/x-test", nil)'
assert x.count(old)==1
x=x.replace(old,'''k:=names[3*i]
			switch f.keys{case "short":k=fmt.Sprintf("s/%05d",i);case "long":k=strings.Repeat("cluster/temp/",12)+k}
			_,e=w.PutObject("b",k,p1cBody(i,112),"application/x-test",nil)''')
x=x.replace("MA761 paged=%t round", "MA761 paged=%t keys=%s round").replace("paged, round, slot, fast", "paged, f.keys, round, slot, fast")
Path("ma761/source/ma761_test.go").write_text(x)
