from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('pl.prefetchRemote(i)','pl.prefetchRemote(i, true)')
assert s.count('m.prefetchRemote(i)')==2
s=s.replace('m.prefetchRemote(i)','m.prefetchRemote(i, false)')
sub('func (m *manifestReader) prefetchRemote(i int) {','func (m *manifestReader) prefetchRemote(i int, wholeRecords bool) {')
a=s.index('func (m *manifestReader) prefetchRemote(');z=s.index('// span serves',a);q=s[a:z]
before='if lo > 0 || hi < length {'
assert q.count(before)==1
q=q.replace(before,'if !wholeRecords && (lo > 0 || hi < length) {')
q=q.replace('still costs one round trip.','still costs one round trip. The pipelined reader\n\t\t\t// instead reads complete records at both edges.')
p.write_text(s[:a]+q+s[z:])
