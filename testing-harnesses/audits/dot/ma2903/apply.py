from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agAppendHooks(');b=s.index('// agWrite writes',a)
x=s[a:b]
k='\t\t\tbuf = append(buf, fr...)'
assert x.count(k)==1
x=x.replace(k,'''			if ma2903Borrow.Load() && len(ents)==1 {
				buf=fr[:len(fr):len(fr)]
			}else{
				buf=append(buf,fr...)
			}
''',1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2903Borrow atomic.Bool\n\n'+x+s[b:])
