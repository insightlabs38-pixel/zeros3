import pathlib,subprocess,sys,hashlib
base=pathlib.Path(sys.argv[1]);study=pathlib.Path(sys.argv[2]);s=base.read_text()
a='// and decodes supported primitive methods (raw, gzip, bzip2, rANS4x8).'
assert s.count(a)==1;s=s.replace(a,'// and decodes supported primitives (raw, gzip, bzip2, rANS4x8 and Nx16).')
a='if b.Method==4{p,_,e:=cramRANS4x8Decode(raw,int(b.DecodedSize));return p,e}'
assert s.count(a)==1;s=s.replace(a,a+'\n if b.Method==5{return cramNxDecode(raw,int(b.DecodedSize),maxBytes,0)}')
mark=s.index('// CRAMBlockView is a pinned immutable FileTree CRAM v3 framing directory.')
region='package main\n\n'+s[mark:]+'\n'+(study/'nx16-native.go.txt').read_text()
fmt=subprocess.run(['gofmt'],input=region,text=True,capture_output=True,check=True).stdout
s=s[:mark]+fmt.split('\n',2)[2];out=study/'candidate.tmp';out.write_text(s)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(base),str(out)],capture_output=True,text=True);assert r.returncode==1;rout=r.stdout
(study/'native.patch').write_text(rout);out.unlink();print('dependency',hashlib.sha256(base.read_bytes()).hexdigest(),'patch lines',len(rout.splitlines()))
