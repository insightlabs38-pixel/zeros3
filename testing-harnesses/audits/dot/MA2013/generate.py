from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *remoteStore) seed(');b=s.index('// settle publishes',a)
v=s[a:b];assert v.count('if name != "" {')==1
v=v.replace('if name != "" {','if name != "" && ma2013Admission.Load() == 0 {',1)
s=s[:a]+'var ma2013Admission atomic.Int64\n\n'+v+s[b:]
a='func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'
assert s.count(a)==1
s=s.replace(a,a+'\n\tif ma2013Admission.Load()==2 { return }',1)
p.write_text(s)
