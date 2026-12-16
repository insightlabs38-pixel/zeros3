import sys
from pathlib import Path
from sys import argv
import subprocess,tempfile
a,b,scratch,gap,helper=map(Path,argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4312-helpers-') as temp:
    d=Path(temp)
    x=d/'a.go'
    g=d/'g.go'
    subprocess.run([sys.executable,str(scratch),str(a),str(x),str(d/'stock-list.go')],check=True)
    subprocess.run([sys.executable,str(gap),str(a),str(g)],check=True)
    s=x.read_text()
    z=g.read_text()
p=s.index('func (r *packRunReader) read(');q=s.index('// nativeColdRecords',p)
c=z.index('func (r *packRunReader) read(');d=z.index('// nativeColdRecords',c)
s=s[:p]+z[c:d]+s[q:]
i=s.index('func (srv *Server) handleListObjectsV2(')
j=s.index('// xmlAppendListKey',i)
f=s[i:j]
x='''	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
assert f.count(x)==1
f=f.replace(x,'''	var plan *ma4312Timestamps
	if ma4312Enable.Load() && len(page.contents)>=128 {
		plan=srv.store.ma4312LoadTimes(page.contents)
	}
	for i, obj := range page.contents {
		var createdAt time.Time
		var merr error
		if plan!=nil && plan.valid[i] && srv.store.packSnap()==plan.st && !srv.store.chunkRetired(obj.entry.manifestSHA256) {
			createdAt=plan.times[i]
		} else {
			createdAt, merr = srv.store.manifestCreatedAt(obj.entry, h)
		}''')
s=s[:i]+f+s[j:]
z='man, err := s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)'
assert s.count(z)==1
s=s.replace(z,'ma4312Scalars.Add(1)\n\t'+z)
x=helper.read_text()
assert x.startswith('// LIST timestamp batching experiment')
i=s.index("func (srv *Server) handleListObjectsV2(")
s=s[:i]+x+'\n'+s[i:]
# keep insertion anchored by function, never by a pre-replacement index
b.write_text(s)
