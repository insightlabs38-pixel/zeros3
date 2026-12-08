from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[('dst io.Writer\n\tw   *flate.Writer','dst *bytes.Buffer\n\tw   *flate.Writer'),
       ('p := &planDeflater670{dst: io.Discard}','p := &planDeflater670{}'),
       ('p.dst = io.Discard\n\tplanDeflators670.Put(p)','p.dst = nil\n\tplanDeflators670.Put(p)')]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
Path(argv[2]).write_text(s)
