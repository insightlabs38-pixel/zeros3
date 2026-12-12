from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='type reconFamily struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n\tma1717CrossN,ma1717CrossD int')
a=s.index('func (s *Store) probeReconFamily(');b=s.index('// isHeader reports',a)
q=s[a:b]
o='a = cs[len(cs)/2]'
assert q.count(o)==1
q=q.replace(o,o+'''
				if ma1717CountDuringProbe{
					cl:=a/reconCluster
					f.ma1717CrossD+=len(cs)
					for _,coord:=range cs{if coord/reconCluster!=cl{f.ma1717CrossN++}}
				}''')
s=s[:a]+'var ma1717CountDuringProbe bool\n\n'+q+s[b:]
p.write_text(s)
