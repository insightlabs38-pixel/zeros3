from pathlib import Path
import sys
base,out=sys.argv[1:];s=Path(base).read_text()
a=s.index('func (k *repDXwalker) classData(');z=s.index('\n// Port source',a)
f=s[a:z];old='\n\t\ttot := uint64(sizes[0])';assert f.count(old)==1
f=f.replace(old,'\n\t\tif ma108Class!=nil{ma108Class(c.p-start,sizes)}'+old)
s=s[:a]+f+s[z:]
a=s.index('func (k *repDXwalker) codeItems(');z=s.index('\n// Port source',a)
f=s[a:z];old='\n\t\tbase := c.p';assert f.count(old)==1
f=f.replace(old,'\n\t\tif ma108Code!=nil {ma108Code(isz,tries)}'+old)
Path(out).write_text(s[:a]+f+s[z:]+'''
var ma108Class func(int64,[4]uint32)
var ma108Code func(uint32,uint32)
''')
