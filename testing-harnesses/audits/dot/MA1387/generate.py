from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1382/src/zeros3.go').read_text()
pool=(q/'ma1381/src/zeros3.go').read_text()
tag='func (srv *Server) handleListObjectsV2('
i=pool.index('// Wide LIST pages can recycle their XML body scratch.')
j=pool.index(tag,i)
s=s.replace(tag,pool[i:j]+tag)
head='b := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)'
i=s.index(tag)
assert s[i:].count(head)==1
a=pool.index('\n\tvar b []byte',j)+1
b=pool.index('\n\tb = xmlAppendElem(b, "Name", bucket)',a)
s=s[:i]+s[i:].replace(head,pool[a:b].lstrip(),1)
(p/'src/zeros3.go').write_text(s)
