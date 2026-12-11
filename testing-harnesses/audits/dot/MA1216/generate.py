from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1204/src/zeros3.go').read_text()
a='''var scratch []byte
  var work *[]byte
  if ma1204Stack.Load(){work=&scratch}'''
assert s.count(a)==1
s=s.replace(a,'var scratch []byte',1)
a='size-idx*remotePageBytes)),work)'
assert s.count(a)==1
s=s.replace(a,'size-idx*remotePageBytes)),&scratch)',1)
assert 'ma1204' not in s
(p/'src/zeros3.go').write_text(s.replace('func (c *remoteDiskCache) getWithScratch','// getWithScratch keeps a frame only on a failed probe. A successful page\n// owns its bytes and may outlive the synchronous fill that found it.\nfunc (c *remoteDiskCache) getWithScratch',1))
