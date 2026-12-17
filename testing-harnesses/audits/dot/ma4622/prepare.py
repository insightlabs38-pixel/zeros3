from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (m *remoteRootManifest) encode()')
j=s.index('// decodeRemoteRootManifest',i)
f=s[i:j]
n='	b := make([]byte, 0, 128+len(m.Entries)*remoteRootEntryBytes+32)'
r='''	total, ok := rootWireSize4622(len(m.Repository),len(m.Backup),len(m.StoreID),len(m.Entries))
	if !ok {
		return nil, errors.New("root manifest: exceeds the wire size limit")
	}
	b := make([]byte, 0, total)'''
assert f.count(n)==1
f=f.replace('func (m *remoteRootManifest) encode()', 'func (m *remoteRootManifest) encodeExact4622()',1).replace(n,r)
g='''func rootWireSize4622(repo,id,store,entries int)(int,bool){
	// Three two-byte lengths, creation timestamp, inventory hash,
	// inventory length, count, and the final digest.
	header := len(remoteRootMagic)+6+repo+id+store+8+sha256.Size+8+8+sha256.Size
	if entries<0 || header>remoteRootMaxBytes || entries>(remoteRootMaxBytes-header)/remoteRootEntryBytes {
		return 0,false
	}
	return header+entries*remoteRootEntryBytes,true
}
'''
b.write_text('package main\nimport("encoding/binary";"crypto/sha256";"errors")\n'+f+g)
