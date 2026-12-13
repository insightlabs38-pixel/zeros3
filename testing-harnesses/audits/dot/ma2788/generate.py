from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func packPrimary(')
b=s.index('\n}\n',a)+3
f=s[a:b]
f=f.replace('var locs [4]packLoc\n\tls := st.appendLocs(locs[:0], sum)','loc, found := st.lookup(sum)')
f=f.replace('len(ls) == 0','!found').replace('ls[0]','loc')
assert 'appendLocs' not in f and 'loc, found := st.lookup(sum)' in f
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
