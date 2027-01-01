from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode();a=s.index('func (e *lzrcEncoder) encodeBlock(');z=s.index('\n// repLen',a);x=s[a:z]
needle='\t\tpos = e.emit(pos, n)\n';assert x.count(needle)==1
x=x.replace(needle,needle+'\t\tif lzrcTrace5060 != nil { lzrcTrace5060(pos-e.dict) }\n')
s=s[:a]+'// Test-only progress observer, nil for stock and no changes to coding state.\nvar lzrcTrace5060 func(int)\n'+x+s[z:]
Path(sys.argv[2]).write_text(s)
