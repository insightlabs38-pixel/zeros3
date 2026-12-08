from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='func openRemoteDiskCache(dir string, limit int64, stats *remoteStats) *remoteDiskCache {'
assert s.count(a)==1
s=s.replace(a,'var receiveStartup648 func(time.Duration, time.Duration, int)\n\n'+a)
a='''	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".rpc") {'''
b='''	begin := time.Now()
	ents, _ := os.ReadDir(dir)
	enum := time.Since(begin)
	begin = time.Now()
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".rpc") {'''
assert s.count(a)==1
s=s.replace(a,b)
a='''		c.used += allocatedBytes(filepath.Join(dir, e.Name()))
	}
	return c
}'''
b='''		c.used += allocatedBytes(filepath.Join(dir, e.Name()))
	}
	if receiveStartup648 != nil { receiveStartup648(enum,time.Since(begin),len(ents)) }
	return c
}'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b))
