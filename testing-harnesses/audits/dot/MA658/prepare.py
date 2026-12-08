from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''// put stores page idx of the object cached as name (best effort).
func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'''
b='''// physicalCacheReference658 is a private serialized accounting control, not a
// proposal to put a mutex or synchronous metadata I/O in the hot path.
var physicalCacheReference658 bool

func (c *remoteDiskCache) putPhysicalReference658(name string, idx int64, data []byte) {
	f, fh := c.file(name,true)
	if f == nil {return}
	var fs syscall.Statfs_t
	block:=int64(4096)
	if syscall.Statfs(c.dir,&fs)==nil && fs.Bsize>0 {block=fs.Bsize}
	off:=idx*c.slot()
	n:=len(data)+8
	reserve:=((off%block+int64(n)+block-1)/block+2)*block
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.files[name]!=f || f.f!=fh || reserve>c.limit {return}
	if c.used>c.limit-reserve {c.evictTo(name,min(c.limit*9/10,c.limit-reserve))}
	if c.used>c.limit-reserve || !cacheSpare(c.dir,reserve){c.stats.DiskSkips.Add(1);return}
	buf:=make([]byte,n)
	copy(buf,data)
	copy(buf[len(data):],remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:],remoteDiskCRC(idx,data))
	_,err:=fh.WriteAt(buf,off)
	receipt:=f.base+reserve // conservative fallback if a metadata call fails
	if info,e:=fh.Stat(); e==nil {
		if st,ok:=info.Sys().(*syscall.Stat_t);ok {receipt=st.Blocks*512}
	}
	c.used+=receipt-f.base
	f.base=receipt
	if err==nil {c.stats.DiskWrites.Add(1)}
}

// put stores page idx of the object cached as name (best effort).
func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
	if physicalCacheReference658 {
		c.putPhysicalReference658(name,idx,data)
		return
	}'''
assert s.count(a)==1
s=s.replace(a,b)
a='''	f := c.files[victim]
		c.closeHandle(f)
		os.Remove(filepath.Join(c.dir, victim))
		c.used -= f.base + int64(len(f.slots))*c.slot()'''
b='''	f := c.files[victim]
		c.closeHandle(f)
		if err:=os.Remove(filepath.Join(c.dir,victim));err!=nil && physicalCacheReference658 {return}
		c.used -= f.base + int64(len(f.slots))*c.slot()'''
assert s.count(a)==1
s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
