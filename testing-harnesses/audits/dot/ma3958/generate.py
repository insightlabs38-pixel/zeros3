from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.decode.go')
try:
    subprocess.run([sys.executable,'lr950/generate.py',str(a),str(c)],check=True)
    s=c.read_text().replace('lr950Mode == 0','ma3958Mode & 2 == 0')
finally:
    c.unlink(missing_ok=True)
i=s.index('func verifyMetadataArchive(');j=s.index('func (s *Store) verifyMetadataPages(',i)
p=s[i:j]
x='''body := make([]byte, p.size)
		_, err := f.ReadAt(body, p.at)'''
assert p.count(x)==1
p=p.replace(x,'''var body []byte
    if ma3958Mode & 1 != 0 {body=frame[:p.size]} else {body=make([]byte,p.size)}
    _,err:=f.ReadAt(body,p.at)''')
p=p.replace('f.ReadAt(head[:], at)','scanRead(head[:], at)').replace('f.ReadAt(frame[:size], at)','scanRead(frame[:size], at)')
x='frame := make([]byte, metaPageLimit)'
assert p.count(x)==1
p=p.replace(x,x+'''
    scanRead:=func(p []byte,off int64)(int,error){
      n,e:=f.ReadAt(p,off)
      ma3958Reads++;ma3958ReadBytes+=n
      return n,e
    }''')
b.write_text(s[:i]+p+s[j:])
