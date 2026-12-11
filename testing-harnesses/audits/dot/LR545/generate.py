from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type nsTableIter struct');b=s.index('// step decodes the next row',a)
q=s[a:b].replace('firstPage int','firstPage int\n\tnoCacheAdmission bool',1)
q=q.replace('''	it := &nsTableIter{t: t}''','''	return t.iterAdmitting(from, true)
}
func (t *nsTable) iterAdmitting(from string, admit bool) *nsTableIter {
	it := &nsTableIter{t: t,noCacheAdmission:!admit}''')
q=q.replace('b, err := it.t.pageAdmit(it.pg, admit)','b, err := it.t.pageAdmit(it.pg, admit && !it.noCacheAdmission)')
assert q.count('noCacheAdmission')==3
s=s[:a]+q+s[b:]
a=s.index('func newNSView[');b=s.index('// next moves',a)
q=s[a:b]
x=q.index('\tv := &nsView')
decl=q[:x].replace('func newNSView[','func newNSViewAdmitting[').replace('t *nsTable, from string,','t *nsTable, from string, admit bool,')
q=q[:x]+'''	return newNSViewAdmitting(t,from,true,dead,dec,layers...)
}

'''+decl+q[x:].replace('t.iter(from)','t.iterAdmitting(from,admit)')
s=s[:a]+q+s[b:]
s=s.replace('func (s *Store) nsWriteGeneration(', 'var lr545NoBuildAdmit bool\n\nfunc (s *Store) nsWriteGeneration(')
s=s.replace('newNSView(snap.obj, "", nsObjDead','newNSViewAdmitting(snap.obj, "", !lr545NoBuildAdmit, nsObjDead').replace('newNSView(snap.hist, "", nsHistDead','newNSViewAdmitting(snap.hist, "", !lr545NoBuildAdmit, nsHistDead')
p.write_text(s)
