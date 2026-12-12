from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'lr564/generate.py',str(p)],check=True)
s=p.read_text()
o='func (f *packFile) Read(p []byte) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.Read(p)'
assert s.count(o)==1
s=s.replace(o,'''func (f *packFile) Read(p []byte) (int, error) {
	if f.body == nil {
		n,err:=f.File.Read(p)
		lr564PackCalls.Add(1)
		lr564PackBytes.Add(int64(n))
		return n,err''')
p.write_text(s)
