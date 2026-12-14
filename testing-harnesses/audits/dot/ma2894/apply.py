from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agReloadLocked()');b=s.index('// agRefresh brings',a)
x=s[a:b]
k='\tfor _, q := range seqs {'
assert x.count(k)==1
x=x.replace(k,k+'''
		if ma2894Direct.Load(){
			if err:=ma2890OpenApply(x,s.agPath(q),q,true);err!=nil{
				x.reset()
				return err
			}
			continue
		}
''',1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2894Direct atomic.Bool\n\n'+x+s[b:])
