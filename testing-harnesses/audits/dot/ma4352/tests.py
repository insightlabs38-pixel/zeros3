from pathlib import Path
import sys
p,t,q=map(Path,sys.argv[1:])
s=p.read_text();i=s.index('func (srv *Server) handleListObjectsV2(')
j=s.index('// xmlAppendListKey',i)
q.write_text(t.read_text()+'\n'+s[i:j].replace('func (srv *Server) handleListObjectsV2(', 'func (srv *Server) ma4352StockList('))
