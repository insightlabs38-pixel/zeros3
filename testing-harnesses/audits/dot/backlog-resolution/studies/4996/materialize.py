import pathlib,sys,hashlib,difflib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='3f1561c4500a972652d94a89d621b5d12eca2a33'
s=b.decode();old=s
assert '\n\t"crypto/aes"' in s
s=s.replace('\n\t"crypto/aes"','\n\t"crypto"\n\t"crypto/aes"\n\t"crypto/ed25519"',1)
# Add adjacent to provenance export code rather than unrelated source tail.
a=s.index('// expExportedForms reads exported.json')
s=s[:a]+pathlib.Path(__file__).with_name('implementation.go.txt').read_text()+'\n'+s[a:]
pathlib.Path(__file__).with_name('draft-source.go.txt').write_text(s) if False else None
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
