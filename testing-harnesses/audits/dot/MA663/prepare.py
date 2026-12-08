from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[
 ('rs.invalidate(b.side.Key, b.side.Offset, b.side.Size)','rs.invalidate(b.side.Key, b.side.Offset, b.side.Size, b.side.ObjectSize)'),
 ('st.invalidate(f.body.side.Key, f.body.side.Offset+off, n)','st.invalidate(f.body.side.Key, f.body.side.Offset+off, n, f.body.side.ObjectSize)'),
 ('func (r *remoteStore) invalidate(key string, off, n int64) {','func (r *remoteStore) invalidate(key string, off, n, objectSize int64) {'),
 ('r.disk.drop(name, i)','if width:=min(remotePageBytes,objectSize-i*remotePageBytes); width>0 {r.disk.drop(name,i,width)}'),
 ('c.drop(name, idx)','c.drop(name, idx, int64(n))'),
 ('func (c *remoteDiskCache) drop(name string, idx int64) {','func (c *remoteDiskCache) drop(name string, idx, width int64) {'),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
i=s.index('func (c *remoteDiskCache) drop(')
j=s.index('// evict removes',i)
section=s[i:j].replace('idx*c.slot() + remotePageBytes','idx*c.slot() + width').replace('idx*c.slot()+remotePageBytes','idx*c.slot()+width')
s=s[:i]+section+s[j:]
Path(argv[2]).write_text(s)
