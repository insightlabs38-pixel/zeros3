from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (c *remoteDiskCache) reconcileFile(')
b=s.index('\n}',a)+2
expected='''func (c *remoteDiskCache) reconcileFile(name string, f *remoteDiskFile) {
	var info os.FileInfo
	var err error
	if f.f != nil {
		info, err = f.f.Stat()
	} else {
		info, err = os.Stat(filepath.Join(c.dir, name))
	}
	if err != nil {
		return
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		next := st.Blocks * 512
		c.used += next - f.allocated
		f.allocated = next
		f.dirty = 0
	}
}'''
assert s[a:b]==expected
out='''func (c *remoteDiskCache) reconcileFile(name string, f *remoteDiskFile) {
	var blocks int64
	if f.f != nil {
		info, err := f.f.Stat()
		if err != nil {
			return
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return
		}
		blocks = st.Blocks
	} else {
		// The closed handle has no file descriptor to pin. As with
		// os.Stat, follow the same path and retry interruption; only the
		// physical block count is needed, not an os.FileInfo.
		path := filepath.Join(c.dir, name)
		var st syscall.Stat_t
		for {
			err := syscall.Stat(path, &st)
			if err == syscall.EINTR {
				continue
			}
			if err != nil {
				return
			}
			break
		}
		blocks = st.Blocks
	}
	next := blocks * 512
	c.used += next - f.allocated
	f.allocated = next
	f.dirty = 0
}'''
Path(argv[2]).write_text(s[:a]+out+s[b:])
