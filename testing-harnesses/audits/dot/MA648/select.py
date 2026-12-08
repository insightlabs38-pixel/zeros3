from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func openRemoteDiskCache')
b=s.index('func (c *remoteDiskCache) bytes()',a)
target='c.used += allocatedBytes(filepath.Join(dir, e.Name()))'
assert s[a:b].count(target)==1
q='''		c.used += remoteCacheStartupBlocks(filepath.Join(dir, e.Name()))'''
s=s[:a]+s[a:b].replace('\t\t'+target,q)+'''// remoteCacheStartupBlocks reads the same allocated-block receipt as
// allocatedBytes without constructing FileInfo for every cache file.
func remoteCacheStartupBlocks(path string) int64 {
	var st syscall.Stat_t
	for {
		err := syscall.Stat(path, &st)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return 0
		}
		return st.Blocks * 512
	}
}

'''+s[b:]
Path(argv[2]).write_text(s)
