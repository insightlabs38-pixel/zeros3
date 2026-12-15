from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3808","ma3838").replace("MA3808","MA3838")
s=s.replace("var ma3806Mode int\n","").replace("\tdefer func() { ma3806Mode = 0 }()\n","")
s=s.replace("for mode := range 4 {\n\t\t\t\t\tma3806Mode = mode","for _, mode := range []int{1} {")
x='''					for _, w := range windows {'''
assert s.count(x)==1
s=s.replace(x,'''                    for wi, w := range windows {''')
x='if !bytes.Equal(out.Bytes(), raw[w[0]:w[0]+w[1]]) {'
i=s.index(x)
j=s.index('}',i)+1
x=s[i:j]
assert s.count(x)==1
s=s.replace(x,x+'''
                    if wi==0 && warm && portable.v2 {
                        parsed,e:=carOf(call)
                        mustOK(t,e)
                        if len(parsed.idxMemo)!=0 {t.Fatal("header-only read constructed the trailer index")}
                    }''')
assert "ma3806Mode" not in s
s=s.replace('"bytes"','"bytes"\n "context"')
b.write_text(s+'\n'+c.read_text())
