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
p=p.replace(x,'''	w := io.MultiWriter(f, digest)
	for _, part := range [][]byte{data, ut} {
		if _, err := w.Write(part); err != nil {
			return nil, err
		}
	}''')
b.write_text(s[:lo]+p+s[hi:])
