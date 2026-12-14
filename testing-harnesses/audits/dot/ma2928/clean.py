from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='var ma2924Selective atomic.Bool\n\n'
assert s.count(k)==1
s=s.replace(k,'',1)
a=s.index('	var decided map[[32]byte]bool\n	if ma2924Selective.Load()')
b=s.index('\n	var frames [][]byte',a)
x=s[a:b]
start=x.index('\n		// The enclosing')
end=x.index('\n	}else{')
body='\n'.join(row[1:] for row in x[start+1:end].splitlines())
s=s[:a]+'	var decided map[[32]byte]bool\n'+body+s[b:]
assert 'ma2924' not in s
Path(sys.argv[2]).write_text(s)
