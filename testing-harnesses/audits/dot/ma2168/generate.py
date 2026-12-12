from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
for fun,after in [('func (s *Store) authWriteGrouped(', '// agDropLegacy unlinks'), ('func (s *Store) authPublish(', '// authCheckClosure refuses')]:
    a=s.index(fun);b=s.index(after,a)
    q=s[a:b]
    old='cur, err := s.authLoad(rec.SHA)'
    assert q.count(old)==1
    decl='var err error' if 'authWriteGrouped' in fun else ''
    q=q.replace(old,'''var cur *authRecord
    '''+decl+'''
    if ma2168Mode.Load()!=0 {
        cur,err=s.authLoadRecord(rec.SHA,false,false)
    } else {
        cur,err=s.ma2163StockLoad(rec.SHA)
    }''')
    s=s[:a]+q+s[b:]
p.write_text(s+'\nvar ma2168Mode atomic.Int32\n')
