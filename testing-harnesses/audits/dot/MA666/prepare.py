from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[
 ('rs.invalidate(b.side.Key, b.side.Offset, b.side.Size)','rs.invalidate(b.side.Key, b.side.Offset, b.side.Size, b.side.ObjectSize)'),
 ('st.invalidate(f.body.side.Key, f.body.side.Offset+off, n)','st.invalidate(f.body.side.Key, f.body.side.Offset+off, n, f.body.side.ObjectSize)'),
 ('func (r *remoteStore) invalidate(key string, off, n int64) {','func (r *remoteStore) invalidate(key string, off, n, objectSize int64) {'),
 ('r.disk.drop(name, i)','if width:=min(remotePageBytes,objectSize-i*remotePageBytes); width>0 {r.disk.drop(name,i,width)}'),
 ('c.drop(name, idx)','c.drop(name, idx, int64(n))'),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
start=s.index('// drop clears page idx of name')
end=s.index('// evict removes',start)
s=s[:start]+'''// drop clears an existing page trailer so the page reads as a miss.
// Keep any slot charge until file eviction: the page blocks were not freed.
func (c *remoteDiskCache) drop(name string, idx, width int64) {
    if _, fh := c.file(name, false); fh != nil {
        off := idx*c.slot()+width
        var tr [8]byte
        if _,err:=fh.ReadAt(tr[:],off); err==nil && string(tr[:4])==remoteDiskMagic {
            clear(tr[:])
            _,_ = fh.WriteAt(tr[:],off)
        }
    }
}

'''+s[end:]
Path(argv[2]).write_text(s)
