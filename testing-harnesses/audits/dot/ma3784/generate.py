from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *authRepBody) readSeek(')
j=s.index('func (b *authRepBody) ReadAt',i)
p=s[i:j]
x='''	buf := p[:0:want]
	switch call.Rep.Kind {'''
assert p.count(x)==1
p=p.replace(x,'''	buf := p[:0:want]
	if ma3784Range && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
		read,err:=repRangeReader(call,off,want)
		if err!=nil{return 0,true,err}
		if read==nil{return 0,false,nil}
		if err=read(repAppendWriter{&buf});err!=nil{return 0,true,err}
	}else{
	switch call.Rep.Kind {''')
x='''	if int64(len(buf)) != want {'''
assert p.count(x)==1
p=p.replace(x,'''	}
	if int64(len(buf)) != want {''')
b.write_text(s[:i]+p+s[j:])
