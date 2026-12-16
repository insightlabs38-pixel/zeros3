from pathlib import Path
import subprocess,sys,tempfile
p,q,plain=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4346-') as d:
    a=Path(d)/'a.go'
    subprocess.run([sys.executable,str(plain),str(p),str(a)],check=True)
    s=a.read_text()
i=s.index('func ma4330AppendXMLText(');j=s.index('// Boolean has-zero',i)
f=s[i:j]
x='\tlast := 0'
assert f.count(x)==1
f=f.replace(x,'\tlast := 0\n\tblockedUntil:=0\n\tmode:=ma4346Mode.Load()')
x='\t\tif i+8<=len(s) {'
assert f.count(x)==1
f=f.replace(x,'\t\tif i>=blockedUntil && i+8<=len(s) {')
x='\t\t\tif ma4330Plain8(v){i+=8;continue}'
assert f.count(x)==1
f=f.replace(x,x+'''
			// Do not retest a byte window at every scalar step.
			if mode>=2 {blockedUntil=i+8}
			// Hold only an explicitly experimental longer back-off.
			if mode==3 && v&0x8080808080808080!=0 {blockedUntil=i+32}
''')
s=s[:i]+f+s[j:]
q.write_text(s.replace('ma4330Enable.Load()','(ma4346Mode.Load()!=0)'))
