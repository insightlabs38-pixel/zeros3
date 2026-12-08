from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[
 ('var done []*remotePage\n\tfor _, idx := range owned {','var done []*remotePage\n\tvar scratch []byte\n\tfor _, idx := range owned {'),
 ('r.disk.put(name, idx, p.data)','r.disk.putWithScratch(name, idx, p.data, &scratch)'),
 ('done := 0 // pages are published as they arrive, so a reader need not wait for the whole GET','done := 0 // pages are published as they arrive, so a reader need not wait for the whole GET\n\t\t\tvar scratch []byte'),
 ('r.disk.put(name, run[i].k.idx, run[i].data)','r.disk.putWithScratch(name, run[i].k.idx, run[i].data, &scratch)'),
 ('func (c *remoteDiskCache) put(name string, idx int64, data []byte) {','''func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
        c.putWithScratch(name,idx,data,nil)
    }

    // scratch is private to the caller's sequential write loop, and only
    // its bytes are copied before the synchronous WriteAt returns.
    func (c *remoteDiskCache) putWithScratch(name string, idx int64, data []byte, scratch *[]byte) {'''),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
i=s.index('func (c *remoteDiskCache) putWithScratch')
j=s.index('// drop clears',i)
t=s[i:j]
a='buf := make([]byte, len(data)+8)'
assert t.count(a)==1
t=t.replace(a,'''sz:=len(data)+8
    var buf []byte
    if scratch==nil {
        buf=make([]byte,sz)
    } else {
        if cap(*scratch)<sz {
            // A full page can follow a short final page within a seed call.
            *scratch=make([]byte,c.slot())
        }
        buf=(*scratch)[:sz]
    }''')
s=s[:i]+t+s[j:]
Path(argv[2]).write_text(s)
