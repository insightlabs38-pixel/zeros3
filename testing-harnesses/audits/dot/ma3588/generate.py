from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3558/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) ListMultipartUploads(')
j=s.index('// multipartETag',i)
v=s[i:j]
p='cp := prefix + remainder[:idx+len(delimiter)]'
q='page.commonPrefixes = append(page.commonPrefixes, cp)'
assert v.count(p)==v.count(q)==1
v=v.replace('var lastGroupPrefix string','mode:=ma3588Mode.Load()\n\tvar lastGroupPrefix string',1)
v=v.replace(p,'''var cp string
				if mode==0 {cp=prefix+remainder[:idx+len(delimiter)]} else {cp=up.key[:len(prefix)+idx+len(delimiter)]}''',1)
v=v.replace(q,'''if mode==2 {cp=strings.Clone(cp)}
				page.commonPrefixes = append(page.commonPrefixes, cp)''',1)
b.write_text(s[:i]+'var ma3588Mode atomic.Uint32\n\n'+v+s[j:])
