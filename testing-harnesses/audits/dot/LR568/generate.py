from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'lr564/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) ingestStream(')
b=s.index('if objSum != nil {\n\t\tobjSum.Sum',a)
q=s[a:b]
o='if opt.size >= ingestAblate.pipeMin()'
assert q.count(o)==1
q=q.replace(o,'if lr568Fixed==0 && opt.size >= ingestAblate.pipeMin()')
o='for {\n\t\tchunk, err := c.nextView()'
assert q.count(o)==1
q=q.replace(o,'''var fixed []byte
	if lr568Fixed>0 {fixed=make([]byte,lr568Fixed)}
	for {
		var chunk []byte
		var err error
		if fixed==nil{
			chunk,err=c.nextView()
		}else{
			n,e:=io.ReadFull(r,fixed)
			if n>0 && (e==nil||e==io.ErrUnexpectedEOF){chunk=bytes.Clone(fixed[:n])}else{err=e}
		}''')
p.write_text(s[:a]+'var lr568Fixed int\n\n'+q+s[b:])
