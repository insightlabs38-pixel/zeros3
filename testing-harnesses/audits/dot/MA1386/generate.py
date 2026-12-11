from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1375/src/zeros3.go').read_text()
pool=(q/'ma1381/src/zeros3.go').read_text()
cursor=(q/'ma1383/src/zeros3.go').read_text()
tag='func (srv *Server) handleListObjectsV2('
i=pool.index('// Wide LIST pages can recycle their XML body scratch.')
j=pool.index(tag,i)
assert s.count(tag)==1
s=s.replace(tag,pool[i:j]+tag)
head='b := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)'
i=s.index(tag)
assert s[i:].count(head)==1
a=pool.index('\n\tvar b []byte',j)+1
b=pool.index('\n\tb = xmlAppendElem(b, "Name", bucket)',a)
s=s[:i]+s[i:].replace(head,pool[a:b].lstrip(),1)
head='func (s *Store) ListObjectsV2('
sep='// ============================================================================='
a=s.index(head);b=s.index(sep,a)
c=cursor.index(head);d=cursor.index(sep,c)
s=s[:a]+cursor[c:d]+s[b:]
(p/'src/zeros3.go').write_text(s)
for src in (
    'ma1375/src/ma1375_test.go',
    'ma1375/src/ma1375_fallback_test.go',
    'ma1381/src/ma1381_xml_pool_test.go',
    'ma1383/src/ma1383_release_paths_test.go',
    'ma1383/src/ma1383_baseline_test.go',
):
 src=q/src
 (p/'src'/src.name).write_bytes(src.read_bytes())
