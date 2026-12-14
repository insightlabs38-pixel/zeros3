from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) identity(');b=s.index('func (rs *locRunSet) close()',a)
copy=s[a:b].replace('func (rs *locRunSet) identity(t tier, id, path string)', 'func ma2859Observe(t tier, id, path string, cache map[locPackKey]packIndexIdentity)',1)
copy=copy.replace('rs.ident[key]', 'cache[key]')
copy=copy.replace('\tcache[key] = v\n','')
assert 'rs.ident' not in copy
Path(sys.argv[2]).write_text(s[:b]+copy+s[b:])
