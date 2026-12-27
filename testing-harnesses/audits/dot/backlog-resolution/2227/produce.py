from pathlib import Path
import tarfile,io,hashlib,json
d=Path(__file__).parent
base=Path('/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar')
with tarfile.open(base) as t:
  files={m.name.rstrip('/'):t.extractfile(m).read() for m in t if m.isfile()}
print('actual regular files',len(files), 'base sha',hashlib.sha256(base.read_bytes()).hexdigest())
for name in ['etc/alpine-release','etc/apk/arch','etc/apk/repositories','etc/fstab','bin/busybox']:
 assert name in files,name
def put(t,name,raw):
 m=tarfile.TarInfo(name);m.size=len(raw);m.mtime=0;m.mode=0o644;t.addfile(m,io.BytesIO(raw))
def symlink(t,name,to,hard=False):
 m=tarfile.TarInfo(name);m.type=tarfile.LNKTYPE if hard else tarfile.SYMTYPE;m.linkname=to;m.mtime=0;t.addfile(m)
with tarfile.open(d/'overlay1.tar','w',format=tarfile.USTAR_FORMAT) as t:
 # Add same-layer entry before opaque marker; it must survive regardless of order.
 put(t,'etc/apk/new-arch',files['etc/apk/arch'])
 put(t,'etc/apk/.wh..wh..opq',b'')
 put(t,'etc/.wh.alpine-release',b'')
 put(t,'etc/alpine-release',b'new-version\n')
 put(t,'etc/.wh.fstab',b'')
 # Hardlink must reference the lower snapshot's original byte identity.
 symlink(t,'etc/original-release','etc/alpine-release',hard=True)
 symlink(t,'etc/crontabs/root','/dev/null')
 put(t,'etc/renamed-repositories',files['etc/apk/repositories'])
with tarfile.open(d/'overlay2.tar','w',format=tarfile.USTAR_FORMAT) as t:
 put(t,'etc/alpine-release',b'next-version\n')
 put(t,'etc/apk',b'replaced-directory\n')
 put(t,'bin/.wh.busybox',b'')
# Independent expected regular-file map: start from actual names, explicitly
# remove affected prefixes and entries; preserve same-layer new file until
# second layer replaces its parent.
expected=dict(files)
for k in list(expected):
 if k.startswith('etc/apk/') or k in ('etc/alpine-release','etc/fstab','etc/crontabs/root'):expected.pop(k)
expected['etc/apk/new-arch']=files['etc/apk/arch']
expected['etc/alpine-release']=b'new-version\n'
expected['etc/original-release']=b'new-version\n'
expected['etc/renamed-repositories']=files['etc/apk/repositories']
def digest_map(m):return {k:hashlib.sha256(v).hexdigest() for k,v in sorted(m.items())}
one=digest_map(expected)
for k in list(expected):
 if k.startswith('etc/apk/') or k=='bin/busybox':expected.pop(k)
expected['etc/apk']=b'replaced-directory\n'
expected['etc/alpine-release']=b'next-version\n'
(d/'fixture.json').write_text(json.dumps({'base':digest_map(files),'one':one,'two':digest_map(expected),'source':str(base),'layers':{'overlay1.tar':hashlib.sha256((d/'overlay1.tar').read_bytes()).hexdigest(),'overlay2.tar':hashlib.sha256((d/'overlay2.tar').read_bytes()).hexdigest()}},indent=1)+'\n')
print('actual original / one / two regular names',len(files),len(one),len(expected))
