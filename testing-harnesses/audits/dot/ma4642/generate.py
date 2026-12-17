from pathlib import Path
import sys
base,out,variants=map(Path,sys.argv[1:])
s=base.read_text()
v=variants.read_text()
start='func (m *remoteRootManifest) encode()'
i=s.index(start)
j=s.index('// decodeRemoteRootManifest',i)
f=v[v.index('func (m *remoteRootManifest) encodeExact4622()'):]
f=f.replace('encodeExact4622','encode',1).replace('rootWireSize4622','remoteRootWireSize')
needle='	header := len(remoteRootMagic)+6'
assert f.count(needle)==1
f=f.replace(needle,'''	if repo<0 || repo>256 || id<0 || id>256 || store<0 || store>256 {
		return 0,false
	}
	header := len(remoteRootMagic)+6''')
out.write_text(s[:i]+f+'\n'+s[j:])
