from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func (s *Store) manifestCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {'
assert s.count(o)==1
n='''var lr549Probe func([32]byte,bool)

'''+o+'''
	peek:=s.mcache.peek(obj.manifestSHA256,obj.manifestUUID)
	if lr549Probe!=nil{lr549Probe(obj.manifestSHA256,peek!=nil)}'''
s=s.replace(o,n).replace('if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {\n\t\treturn sm.man.CreatedAt, nil','if sm := peek; sm != nil {\n\t\treturn sm.man.CreatedAt, nil',1)
p.write_text(s)
