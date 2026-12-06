from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) get(');b=s.index('// Scratch stays',a)
f=s[a:b].replace('''	f, fh := c.file(name, false)''','''	var scratch []byte
	return c.getWithScratch(name, idx, n, &scratch)
}

// getWithScratch can reuse an unretained full-page read buffer after a miss.
// An intact page transfers its backing storage to the caller.
func (c *remoteDiskCache) getWithScratch(name string, idx int64, n int, scratch *[]byte) ([]byte, bool) {
	f, fh := c.file(name, false)''',1)
f=f.replace('''	buf := make([]byte, n+8)''','''	var buf []byte
	full := int64(n)==remotePageBytes
	if full {
		if *scratch==nil {
			*scratch=make([]byte,n+8)
		}
		buf=*scratch
	} else {
		buf=make([]byte,n+8)
	}''',1)
f=f.replace('''	return buf[:n:n], true''','''	if full {
		*scratch=nil
	}
	return buf[:n:n], true''',1)
assert f!=s[a:b];s=s[:a]+f+s[b:]
a=s.index('func (r *remoteStore) fill(');b=s.index('// readAt reads',a)
f=s[a:b].replace('''		kept := owned[:0]''','''		kept := owned[:0]
		var scratch []byte''',1).replace('r.disk.get(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)))','r.disk.getWithScratch(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)), &scratch)',1)
assert f!=s[a:b];p.write_text(s[:a]+f+s[b:])
