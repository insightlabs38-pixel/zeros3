from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (t *nsTable) iter(')
j=s.index('func (it *nsTableIter) load()',i)
a=s[i:j]
b=a.replace('''	it := &nsTableIter{t: t}
''','''	it := new(nsTableIter)
	t.resetIter(it, from)
	return it
}

// resetIter keeps only the owned key scratch and starts an otherwise new
// positioned table iterator. The page lookup and validation path is unchanged.
func (t *nsTable) resetIter(it *nsTableIter, from string) {
	key := it.key[:0]
	*it = nsTableIter{t: t, key: key}
''',1)
x=b.index('func (t *nsTable) resetIter')
b=b[:x]+b[x:].replace('return it','return')
s=s[:i]+b+s[j:]
q='''	v.base = v.base.t.iter(k)
'''
assert s.count(q)==1
p.write_text(s.replace(q,'''	v.base.t.resetIter(v.base, k)
'''))
