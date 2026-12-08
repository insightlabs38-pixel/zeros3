from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (c *remoteDiskCache) putConcurrentReceipts660')
b=s.index('// put stores page',a)
t=s[a:b]
open_='''\tf, fh := c.file(name, true)
\tif f == nil {
\t\treturn
\t}
\tf.writeMu660.Lock()
\tdefer f.writeMu660.Unlock()
'''
assert t.count(open_)==1
t=t.replace(open_,'',1)
assert t.count('if c.closed || c.files[name] != f || f.f != fh {')==2
t=t.replace('if c.closed || c.files[name] != f || f.f != fh {','if c.closed {',1)
verify='''\tc.mu.Lock()
\tif c.closed || c.files[name] != f || f.f != fh {'''
assert t.count(verify)==1
t=t.replace(verify,open_+verify)
Path(argv[2]).write_text(s[:a]+t+s[b:])
