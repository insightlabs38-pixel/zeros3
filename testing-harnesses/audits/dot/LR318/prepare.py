from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func (r *remoteStore) seed(')
j=s.index('// settle publishes',i)
x=s[i:j]
assert x.count('if name != "" {')==1
x=x.replace('if name != "" {','if name != "" && !lr318BypassSeedDisk {')
Path(argv[2]).write_text(s[:i]+'var lr318BypassSeedDisk bool\n\n'+x+s[j:])
