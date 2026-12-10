from pathlib import Path
d=Path(__file__).parent;p=d/'source'/'zeros3.go';s=p.read_text()
a=s.index('func decodeSealBlock(')
j=s.index(' {\n',a)+3
assert 'path string, e sealIndexEntry' in s[a:j]
new='''	if l:=ma792Active.Load();l!=nil {
		if b,ok:=l.blocks[ma792Address{source:path,at:e.logOff}];ok {
			l.reads.Add(1)
			return ma792Read(b,e)
		}
	}
'''
s=s[:j]+new+s[j:]
p.unlink();p.write_text(s[:a]+(d/'shadow.go.txt').read_text()+s[a:])
