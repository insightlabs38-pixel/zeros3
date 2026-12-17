from pathlib import Path
import sys
base,out,donor=map(Path,sys.argv[1:])
s=base.read_text()
variant=donor.read_text()
i=variant.index('const registryDigestSlot4636')
j=variant.index('func newRegistry4636',i)
h=variant[i:j]
old='''	if e := g.validate(); e != nil {
		return nil, e
	}
'''
assert h.count(old)==1
h=h.replace(old,'').replace('registryDigestSlot4636','remoteRegistryDigestSlot').replace('registryDigestSuffix4636','remoteRegistryDigestSuffix').replace('sealRemoteRegistry4636','sealRemoteRegistryCanonical')
i=s.index('func (g *remoteRegistry) encode()')
j=s.index('func (g *remoteRegistry) root(',i)
f=s[i:j]
a='return sealJSON(g, &g.Sum)'
assert f.count(a)==1
out.write_text(s[:i]+h+f.replace(a,'return sealRemoteRegistryCanonical(g)')+s[j:])
