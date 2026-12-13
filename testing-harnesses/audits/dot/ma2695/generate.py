from pathlib import Path
import sys
src, prior, hardened, tst, target, oldfile, newtest=map(Path,sys.argv[1:])
s=src.read_text(); p=prior.read_text(); h=hardened.read_text(); t=tst.read_text()
def grab(s,name):
 a=s.index('func '+name+'('); b=s.index('\n}\n',a)+3
 return s[a:b]
def edit(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
old=grab(s,'(s *Store) buildProjection')
assert old==grab(h,'(s *Store) buildProjection')
oldfile.write_text('package main\nimport("strings";"unicode/utf8")\n'+edit(old,'buildProjection(','ma2695OldBuildProjection('))
for name in ('projectionIdentity','projectionEntryDigest'):
 s=edit(s,grab(s,name),edit(grab(p,'ma2689_'+name),'ma2689_'+name,name))
capture=grab(p,'(s *Store) ma2689Capture').replace('ma2689Capture','captureProjectionInputs').replace('ma2689Entry','projectionInput')
new=grab(p,'(s *Store) ma2689Combined').replace('ma2689Combined','buildProjection').replace('ma2689Capture','captureProjectionInputs')
new=edit(new,'ma2689_projectionIdentity(','projectionIdentity(')
new=edit(new,'''digest := ma2689_projectionEntryDigest(scope.boundary, key, id)
		row := projectionRow{key: key, sum: id, hint: binary.BigEndian.Uint32(digest[:4])}''','''row := newProjectionRow(scope.boundary, key, id)''')
loc=s.rindex('// buildProjection',0,s.index(old))
s=s[:loc]+'''// projectionInput keeps the verified lookup identity in typed form rather
// than materialising a printable snapshot row that is not published here.
type projectionInput struct {
	key, uuid string
	sha [32]byte
}

'''+capture+'\n'+s[loc:]
s=edit(s,old,new)
target.write_text(s)
t=edit(t,'{"stock", s.buildProjection}', '{"stock", s.ma2695OldBuildProjection}')
t=edit(t,'{"combined", s.ma2689Combined}', '{"combined", s.buildProjection}')
newtest.write_text(t)
