from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func (c *remoteDiskCache) evictTo(')
j=s.index('// forget deletes',i)
x=s[i:j]
assert x.count('\t\tfor n, f := range c.files {')==1
x=x.replace('\t\tfor n, f := range c.files {','\t\tif trackVictims652 != nil { trackVictims652(len(c.files)) }\n\t\tfor n, f := range c.files {')
Path(argv[2]).write_text(s[:i]+'var trackVictims652 func(int)\n\n'+x+s[j:])
