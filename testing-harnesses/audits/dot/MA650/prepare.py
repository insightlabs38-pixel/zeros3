from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
start=s.index('func (c *remoteDiskCache) evictTo(')
end=s.index('// forget deletes',start)
x=s[start:end]
how=argv[2]
assert how in ('stock','cursor','clean')
if how!='stock':
    before='''	for c.used > target {'''
    after='''	var prior []os.DirEntry
	var scannedPrior bool
	for c.used > target {'''
    assert x.count(before)==1
    x=x.replace(before,after)
    before='''			ents, _ := os.ReadDir(c.dir)
			for _, e := range ents {
				if n := e.Name(); n != keep && c.files[n] == nil && strings.HasSuffix(n, ".rpc") {
					c.used -= allocatedBytes(filepath.Join(c.dir, n))
					os.Remove(filepath.Join(c.dir, n))
					c.stats.DiskEvictions.Add(1)
					victim = n
					break
				}
			}'''
    after='''			if !scannedPrior {
				prior, _ = os.ReadDir(c.dir)
				scannedPrior = true
			}
			for len(prior) > 0 {
				e := prior[0]
				prior = prior[1:]
				if n := e.Name(); n != keep && c.files[n] == nil && strings.HasSuffix(n, ".rpc") {
					path := filepath.Join(c.dir, n)
					charge := allocatedBytes(path)
					if err := os.Remove(path); err != nil {
						continue // keep its allocation charged
					}
					c.used -= charge
					c.stats.DiskEvictions.Add(1)
					victim = n
					break
				}
			}'''
    assert x.count(before)==1
    x=x.replace(before,after)
if how!='clean':
    x='var countPrior650 func(int)\n\n'+x
    a='ents, _ := os.ReadDir(c.dir)'
    b='prior, _ = os.ReadDir(c.dir)'
    if how=='stock':
        assert x.count(a)==1
        x=x.replace(a,a+'\n\t\t\tif countPrior650 != nil { countPrior650(len(ents)) }')
    else:
        assert x.count(b)==1
        x=x.replace(b,b+'\n\t\t\t\tif countPrior650 != nil { countPrior650(len(prior)) }')
Path(argv[3]).write_text(s[:start]+x+s[end:])
