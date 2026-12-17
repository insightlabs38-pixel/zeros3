from pathlib import Path
import sys
a,b,fixture=map(Path,sys.argv[1:])
s=a.read_text();both=fixture.read_text()
i=s.index('func (g *remoteRegistry) validate()')
j=s.index('\nfunc decodeRemoteRegistry',i)
p=both.index('func (g *remoteRegistry) validate_merge4592()')
q=both.index('func (g *remoteRegistry) validate_adaptive4592()',p)
picked=both[p:q].replace('validate_merge4592()','validate()',1)
assert 'root < len(g.Roots)' in picked and 'seen :=' not in picked
b.write_text(s[:i]+picked+s[j:])
