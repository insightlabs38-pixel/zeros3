from pathlib import Path
p=Path('/tmp/zs-resume/studies/1759/modified.go.txt')
s=p.read_text()
a='func (s *Store) captureCut(ms []CaptureMember, view bool) (*captureCut, error) {'
assert s.count(a)==1
s=s.replace(a,'func (s *Store) captureCut(ms []CaptureMember, view bool) (*captureCut,error){return s.captureCutMode(ms,view,false)}\nfunc (s *Store) captureCutMode(ms []CaptureMember,view,versionHeads bool)(*captureCut,error){',1)
s=s.replace('s.captureTry(ms, view)','s.captureTry(ms,view,versionHeads)',1)
s=s.replace('func (s *Store) captureTry(ms []CaptureMember, view bool)','func (s *Store) captureTry(ms []CaptureMember,view,versionHeads bool)',1)
a='view: view, takes: make([]*scopeTake, len(ms)), histories: make([]*nsView[[]*historyVersionEntry], len(ms))}'
assert s.count(a)==1
s=s.replace(a,'view: view, takes: make([]*scopeTake, len(ms))}\nif versionHeads{c.histories=make([]*nsView[[]*historyVersionEntry],len(ms))}',1)
s=s.replace('s.captureCut(rec.Members, false)','s.captureCutMode(rec.Members,false,true)',1)
s=s.replace('if hv := c.histories[i]; hv != nil {','if c.histories!=nil&&c.histories[i]!=nil{\nhv:=c.histories[i]',1)
p.write_text(s)
