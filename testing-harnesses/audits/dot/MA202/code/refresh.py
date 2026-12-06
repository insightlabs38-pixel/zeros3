from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('type remoteDiskCache struct');b=s.index('// ---- remote bodies',a);f=s[a:b]
f=f.replace('return ((off%b+n+b-1)/b + 1) * b','return ((off%b+n+b-1)/b + 2) * b',1)
f=f.replace('return ((off%b+n+b-1)/b+1)*b','return ((off%b+n+b-1)/b+2)*b',1)
f=f.replace('with a spare block\n// for extent growth','with spare blocks\n// for extent growth',1)
if 'func (c *remoteDiskCache) reconcileFile' not in f:
 p0=f.index('func (c *remoteDiskCache) receipt(');p1=f.index('// put stores',p0)
 f=f[:p0]+'''// refreshFile replaces the in-process charge with the latest block count.
// ext4 can materialize extent metadata later, so stats refresh live files.
func (c *remoteDiskCache) refreshFile(name string,f *remoteDiskFile) bool {
	var info os.FileInfo
	var err error
	if f.f!=nil { info,err=f.f.Stat() } else { info,err=os.Stat(filepath.Join(c.dir,name)) }
	if err!=nil {return false}
	st,ok:=info.Sys().(*syscall.Stat_t)
	if !ok {return false}
	next:=st.Blocks*512
	c.used+=next-f.allocated
	f.allocated=next
	return true
}
func (c *remoteDiskCache) refreshAll() {
	for name,f:=range c.files{c.refreshFile(name,f)}
}
func (c *remoteDiskCache) receipt(name string,f *remoteDiskFile,reserved int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f.inflight--
	c.pending-=reserved
	if c.files[name]!=f {return}
	if !c.refreshFile(name,f) {
		f.allocated+=reserved
		c.used+=reserved
	}
}

'''+f[p1:]
 f=f.replace('defer c.receipt(name, f, fh, reserve)','defer c.receipt(name, f, reserve)')
 f=f.replace('''	return c.used
}

func (c *remoteDiskCache) close()''','''	c.refreshAll()
	return c.used
}

func (c *remoteDiskCache) close()''',1)
 f=f.replace('''	if c.used+c.pending > c.limit-n {
		c.evictTo''','''	if c.used+c.pending > c.limit-n {
		c.refreshAll()
	}
	if c.used+c.pending > c.limit-n {
		c.evictTo''',1)
else:
 f=f.replace('''	if f.dirty == 0 {
		return
	}
''','',1)
p.write_text(s[:a]+f+s[b:])
