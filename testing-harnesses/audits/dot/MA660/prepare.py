from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('var physicalCacheReference658 bool','var physicalCacheReference658 bool\n\nvar concurrentReceipts660 bool\nvar pauseReceipt660 func(string)')
i=s.index('type remoteDiskCache struct')
j=s.index('// ---- remote bodies and the pack overlay',i)
x=s[i:j]
x=x.replace('used    int64' if 'used    int64' in x else 'used   int64','used int64\n\tpending660, block660 int64\n\twriters660 sync.WaitGroup',1)
a='type remoteDiskFile struct {'
x=x.replace(a,a+'\n\twriteMu660 sync.Mutex // per-file cache mutations\n\twriting660 bool // guarded by c.mu; keeps the fd alive')
a='''	c.lru.next, c.lru.prev = &c.lru, &c.lru'''
b='''	if concurrentReceipts660 {
		var fs syscall.Statfs_t
		c.block660=4096
		if syscall.Statfs(dir,&fs)==nil && fs.Bsize>0 {
			c.block660=fs.Bsize
		}
	}
'''+a
assert x.count(a)==1;x=x.replace(a,b)
a='''func (c *remoteDiskCache) close() {
	if c == nil {
		return
	}'''
b=a+'''
	if concurrentReceipts660 {
		c.mu.Lock()
		c.closed=true // excludes new writers before waiting
		c.mu.Unlock()
		c.writers660.Wait()
	}'''
assert x.count(a)==1;x=x.replace(a,b)
a='''	for c.open >= max(1, remoteDiskOpenFiles) && c.lru.prev != &c.lru {
		c.closeHandle(c.lru.prev)
	}'''
b='''	for c.open >= max(1, remoteDiskOpenFiles) && c.lru.prev != &c.lru {
		v:=c.lru.prev
		for v!=&c.lru && v.writing660 {v=v.prev}
		if v==&c.lru {return nil,nil}
		c.closeHandle(v)
	}'''
assert x.count(a)==1;x=x.replace(a,b)
a='''	if physicalCacheReference658 {
		c.putPhysicalReference658(name, f'''
# actual body dispatch
a='''	if physicalCacheReference658 {
		c.putPhysicalReference658(name, idx, data)
		return
	}'''
b='''	if concurrentReceipts660 {
		c.putConcurrentReceipts660(name,idx,data)
		return
	}
'''+a
assert x.count(a)==1;x=x.replace(a,b)
a='''// put stores page idx of the object cached as name (best effort).'''
b='''// putConcurrentReceipts660 holds individual file ownership across the
// write/receipt, but not the global cache mutex or descriptor spare check.
func (c *remoteDiskCache) putConcurrentReceipts660(name string, idx int64, data []byte){
	f,fh:=c.file(name,true)
	if f==nil {return}
	f.writeMu660.Lock()
	defer f.writeMu660.Unlock()
	off:=idx*c.slot(); n:=len(data)+8
	block:=c.block660
	reserve:=((off%block+int64(n)+block-1)/block+2)*block
	if reserve>c.limit || !cacheSpare(c.dir,reserve) {c.stats.DiskSkips.Add(1); return}
	c.mu.Lock()
	if c.closed || c.files[name]!=f || f.f!=fh {c.mu.Unlock();return}
	if c.used+c.pending660>c.limit-reserve {
		c.evictTo(name,min(c.limit*9/10,c.limit-reserve-c.pending660))
	}
	if c.used+c.pending660>c.limit-reserve {
		c.mu.Unlock();c.stats.DiskSkips.Add(1);return
	}
	f.writing660=true
	c.pending660+=reserve
	c.writers660.Add(1)
	c.mu.Unlock()
	defer c.writers660.Done()
	if pauseReceipt660!=nil {pauseReceipt660(name)}
	buf:=make([]byte,n)
	copy(buf,data)
	copy(buf[len(data):],remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:],remoteDiskCRC(idx,data))
	_,err:=fh.WriteAt(buf,off)
	var physical int64=-1
	if info,e:=fh.Stat();e==nil {
		if st,ok:=info.Sys().(*syscall.Stat_t);ok {physical=st.Blocks*512}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if physical<0 {physical=f.base+reserve}
	c.used+=physical-f.base
	f.base=physical
	c.pending660-=reserve
	f.writing660=false
	if err==nil {c.stats.DiskWrites.Add(1)}
}

'''+a
assert x.count(a)==1;x=x.replace(a,b)
a='''func (c *remoteDiskCache) drop(name string, idx int64) {
	if f, fh := c.file'''
b='''func (c *remoteDiskCache) drop(name string, idx int64) {
	if concurrentReceipts660 {
		if f,fh:=c.file(name,false); f!=nil {
			f.writeMu660.Lock()
			defer f.writeMu660.Unlock()
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.closed || c.files[name]!=f || f.f!=fh {return}
			off:=idx*c.slot()+remotePageBytes
			var trailer [8]byte
			if _,err:=fh.ReadAt(trailer[:],off);err!=nil || string(trailer[:4])!=remoteDiskMagic {return}
			clear(trailer[:])
			fh.WriteAt(trailer[:],off)
		}
		return
	}
	if f, fh := c.file'''
assert x.count(a)==1;x=x.replace(a,b)
x=x.replace('if n != keep && f.last < oldest {','if n != keep && !f.writing660 && f.last < oldest {',1)
subText='err != nil && physicalCacheReference658'
assert x.count(subText)==1;x=x.replace(subText,'err != nil && (physicalCacheReference658 || concurrentReceipts660)')
a='''// forget deletes the cache file of an object that no longer exists remotely.
func (c *remoteDiskCache) forget(name string) {
	if c == nil {
		return
	}'''
b='''func (c *remoteDiskCache) forgetWithReceipt660(name string){
	for {
		c.mu.Lock()
		f:=c.files[name]
		if f==nil {
			path:=filepath.Join(c.dir,name)
			charge:=allocatedBytes(path)
			if os.Remove(path)==nil {c.used-=charge}
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
		f.writeMu660.Lock()
		c.mu.Lock()
		if c.files[name]!=f {
			c.mu.Unlock(); f.writeMu660.Unlock();continue
		}
		path:=filepath.Join(c.dir,name)
		if err:=os.Remove(path);err==nil || os.IsNotExist(err) {
			c.closeHandle(f)
			c.used-=f.base
			delete(c.files,name)
		}
		c.mu.Unlock()
		f.writeMu660.Unlock()
		return
	}
}

'''+a+'''
	if concurrentReceipts660 {c.forgetWithReceipt660(name);return}'''
assert x.count(a)==1;x=x.replace(a,b)
s=s[:i]+x+s[j:]
Path(argv[2]).write_text(s)
