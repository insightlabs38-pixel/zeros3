from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func (t *nsTable) page(i int) ([]byte, error) {'
assert s.count(o)==1
s=s.replace(o,'''var lr542ScanPages int

func (t *nsTable) page(i int) ([]byte, error) {
	return t.pageAdmit(i, true)
}

func (t *nsTable) pageAdmit(i int, admit bool) ([]byte, error) {''')
a=s.index('func (t *nsTable) pageAdmit(');b=s.index('// readPage reads page',a)
q=s[a:b];assert q.count('g.cache.put(ck, buf)')==1
s=s[:a]+q.replace('g.cache.put(ck, buf)','if admit {g.cache.put(ck, buf)}')+s[b:]
a=s.index('type nsTableIter struct');b=s.index('// step decodes the next row',a)
q=s[a:b]
q=q.replace('pg      int','pg      int\n\tfirstPage int',1)
q=q.replace('it.pg = t.pageFor(from)','it.pg = t.pageFor(from)\n\tit.firstPage=it.pg')
q=q.replace('b, err := it.t.page(it.pg)','''// Scan misses after the initial pages need not evict demand-read pages.
	admit := lr542ScanPages <= 0 || it.pg-it.firstPage<lr542ScanPages
	b, err := it.t.pageAdmit(it.pg,admit)''')
assert 'it.firstPage=it.pg' in q
s=s[:a]+q+s[b:]
p.write_text(s)
