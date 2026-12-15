from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('ma3836','ma3868').replace('MA3836','MA3868')
s=s.replace('"math/bits"','')
i=s.index('func ma3868VL(')
j=s.index('func TestMA3868CarRangeWidth')
s=s[:i]+s[j:]
s=s.replace('CarRangeWidth','CarSectionBytes')
i=s.index('\t\t\t\t\t\t\t\tif warm {\n\t\t\t\t\t\t\t\t\tparsed',s.index('if !bytes.Equal(got.Bytes()'))
j=s.index('\n\t\t\t\t\t\t\t\tt.Logf',i)
s=s[:i]+s[j:]
s=s.replace('if shape.name == "whole" {\n\t\t\t\t\t\t\trounds = 1\n\t\t\t\t\t\t}', '')
x='e = read(got)'
assert s.count(x)==1
s=s.replace(x,'''if shape.name=="whole" {
                                    n,hash,err:=env.reconstruct(root,got)
                                    e=err
                                    if err==nil && (n!=int64(len(raw)) || hash!=sha256Sum(raw)) {t.Fatal("whole digest differs")}
                                } else { e=read(got) }''')
b.write_text(s+'\n'+c.read_text())
