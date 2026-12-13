from pathlib import Path
import sys
source,scratch,target=map(Path,sys.argv[1:])
s=source.read_text(); c=scratch.read_text()
def body(t, name):
    a=t.index('func '+name+'('); b=t.index('\n}\n',a)+3
    return t[a:b]
def edit(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
p=body(s,'(s *Store) buildProjection')
capture=body(s,'(s *Store) captureSnapshotEntries')
a=capture.index('entries = append(entries, snapshotEntryV1{')
b=capture.index('\n\t\t})',a)+len('\n\t\t})')
capture=edit(capture,capture[a:b],'''entries = append(entries, ma2689Entry{
			key: string(v.key[len(bucket)+1:]), uuid: e.manifestUUID, sha: e.manifestSHA256,
		})''')
capture=capture.replace('captureSnapshotEntries','ma2689Capture').replace('[]snapshotEntryV1','[]ma2689Entry')
tests=['package main\nimport("bytes";"crypto/sha256";"encoding/binary";"strings";"unicode/utf8")',
       'type ma2689Entry struct{key,uuid string;sha [32]byte}',capture]
for func in ('projectionIdentity','projectionEntryDigest'):
    tests.append(edit(body(c,func),'func '+func,'func ma2689_'+func))
for name in ('Scratch','Typed','Meta','Combined'):
    code=edit(p,'buildProjection(', 'ma2689'+name+'(')
    if name in ('Typed','Combined'):
        code=edit(code,'captureSnapshotEntries(', 'ma2689Capture(')
        code=edit(code,'\t\tsum, err := decodeHexSHA256(entry.ManifestSHA256)\n\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n','\t\tsum := entry.sha\n')
        code=code.replace('entry.Key','entry.key').replace('entry.ManifestUUID','entry.uuid')
    if name in ('Meta','Combined'):
        code=edit(code,'prefix := scope.fullPrefix()','prefix := scope.fullPrefix()\n\tvar handles packHandles\n\tdefer handles.close()')
        key='uuid' if name=='Combined' else 'ManifestUUID'
        code=edit(code,'s.readVerifiedManifest(entry.'+key+', sum)','s.readVerifiedManifestH(entry.'+key+', sum, &handles, false)')
    if name in ('Scratch','Combined'):
        code=edit(code,'projectionIdentity(', 'ma2689_projectionIdentity(')
        code=edit(code,'row := newProjectionRow(scope.boundary, key, id)','digest := ma2689_projectionEntryDigest(scope.boundary, key, id)\n\t\trow := projectionRow{key: key, sum: id, hint: binary.BigEndian.Uint32(digest[:4])}')
    tests.append(code)
target.write_text('\n\n'.join(tests))
