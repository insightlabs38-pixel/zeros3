from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('type remoteDiskCache struct');b=s.index('// ---- remote bodies',a);f=s[a:b]
f=f.replace('used   int64','used   int64\n\tpending int64\n\tblock int64',1)
f=f.replace('slots      map[int64]bool // slots this process wrote or found intact (counted in used)\n\tbase       int64          // bytes found allocated at open, counted in used','allocated int64 // charged bytes for this file, including invalidated slots\n\tinflight int')
f=f.replace('''	c := &remoteDiskCache{dir: dir, limit: limit, stats: stats, files: map[string]*remoteDiskFile{}}''','''	var fs syscall.Statfs_t
	block:=int64(4096)
	if syscall.Statfs(dir,&fs)==nil&&fs.Bsize>0 {block=fs.Bsize}
	c := &remoteDiskCache{dir: dir, limit: limit, stats: stats, files: map[string]*remoteDiskFile{},block:block}''')
f=f.replace('slots: map[int64]bool{}, base: allocatedBytes(path)','allocated: allocatedBytes(path)')
g=f.index('// put stores');h=f.index('// drop clears',g)
w=f[g:h]
j=w.index('\tc.mu.Lock()');k=w.index('\tvar buf []byte',j)
w=w[:j]+'''	reserve:=c.writeCharge(idx*c.slot(),int64(len(data)+8))
	if !cacheSpare(c.dir,reserve) {
		c.mu.Lock()
		c.evictTo(name,c.used/2)
		c.mu.Unlock()
		if !cacheSpare(c.dir,reserve) {
			c.stats.DiskSkips.Add(1)
			return
		}
	}
	if !c.reserveWrite(name,f,fh,reserve) {return}
	defer c.receipt(name,f,fh,reserve)
'''+w[k:]
j=w.index('\tc.stats.DiskWrites.Add(1)')
w=w[:j]+'''	c.stats.DiskWrites.Add(1)
}

'''
f=f[:g]+'''// writeCharge reserves the touched filesystem blocks, with a spare block
// for extent growth. A receipt replaces the reservation with actual blocks.
func (c *remoteDiskCache) writeCharge(off,n int64) int64 {
	b:=c.block
	return ((off%b+n+b-1)/b+1)*b
}

func (c *remoteDiskCache) reserveWrite(name string, f *remoteDiskFile, fh *os.File, n int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed||c.files[name]!=f||f.f!=fh||n>c.limit {return false}
	if c.used+c.pending>c.limit-n {
		c.evictTo(name,min(c.limit*9/10,c.limit-n-c.pending))
	}
	if c.used+c.pending>c.limit-n {return false}
	f.inflight++
	c.pending+=n
	return true
}

func (c *remoteDiskCache) receipt(name string,f *remoteDiskFile,fh *os.File,reserved int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f.inflight--
	c.pending-=reserved
	if c.files[name]!=f {return}
	var info os.FileInfo
	var err error
	if f.f!=nil {info,err=f.f.Stat()} else {info,err=os.Stat(filepath.Join(c.dir,name))}
	next:=f.allocated+reserved // fall back conservatively if no allocated-block receipt
	if st,ok:=func()(*syscall.Stat_t,bool) {
		if err!=nil||info==nil{return nil,false};v,ok:=info.Sys().(*syscall.Stat_t);return v,ok
	}();ok { next=st.Blocks*512 }
	c.used+=next-f.allocated
	f.allocated=next
}

'''+w+f[h:]
g=f.index('func (c *remoteDiskCache) dropSized');h=f.index('// evictTo',g)
f=f[:g]+'''func (c *remoteDiskCache) dropSized(name string, idx, width int64) {
	if width <= 0 || width > remotePageBytes {return}
	if f, fh := c.file(name, false); f != nil {
		var word [8]byte
		off:=idx*c.slot()+width
		// Do not manufacture a sparse block when invalidating an absent
		// page. This is only a hint: the real reader still checks the bytes.
		if _,err:=fh.ReadAt(word[:],off);err!=nil||string(word[:4])!=remoteDiskMagic {return}
		clear(word[:])
		fh.WriteAt(word[:], off)
		// Zeroing the trailer does not free its physical allocation.
	}
}

'''+f[h:]
f=f.replace('if n != keep && f.last < oldest {','if n != keep && f.inflight==0 && f.last < oldest {')
f=f.replace('''					c.used -= allocatedBytes(filepath.Join(c.dir, n))
					os.Remove(filepath.Join(c.dir, n))''','''					path:=filepath.Join(c.dir,n)
					charge:=allocatedBytes(path)
					if err:=os.Remove(path);err!=nil && !os.IsNotExist(err) { continue }
					c.used-=charge''')
f=f.replace('''		os.Remove(filepath.Join(c.dir, victim))
		c.used -= f.base + int64(len(f.slots))*c.slot()''','''		if err:=os.Remove(filepath.Join(c.dir,victim));err!=nil&&!os.IsNotExist(err){return}
		c.used-=f.allocated''')
f=f.replace('''		c.used -= f.base + int64(len(f.slots))*c.slot()
		delete(c.files, name)
	} else {
		c.used -= allocatedBytes(path)
	}
	os.Remove(path)''','''		if err:=os.Remove(path);err!=nil&&!os.IsNotExist(err){return}
		c.used-=f.allocated
		delete(c.files,name)
	} else {
		charge:=allocatedBytes(path)
		if err:=os.Remove(path);err!=nil&&!os.IsNotExist(err){return}
		c.used-=charge
	}''')
assert not ('f.slots' in f or 'f.base' in f)
p.write_text(s[:a]+f+s[b:])
