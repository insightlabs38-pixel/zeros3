from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (b *repBuilder) encodeExe(')
hi=s.index('func (t *exeTables) pclnBytes()',lo)
p=s[lo:hi]
x='''	if _, err := io.MultiWriter(f, digest).Write(append(data, ut...)); err != nil {
		return nil, err
	}'''
assert p.count(x)==1
p=p.replace(x,'''	w:=io.MultiWriter(f,digest)
	if ma3794Split {
		if _,err:=w.Write(data);err!=nil{return nil,err}
		if _,err:=w.Write(ut);err!=nil{return nil,err}
	}else if _,err:=w.Write(append(data,ut...));err!=nil{
		return nil,err
	}''')
b.write_text(s[:lo]+p+s[hi:])
