from pathlib import Path
R=Path(__file__).resolve().parents[2];s=(R/'replay5120/zeros3.go').read_text()
a=s.index('func tcZigzag(');b=s.index('// tcStructLen is',a)
c=s.index('// tcFields is a Thrift compact struct');d=s.index('// pqMeta is the footer',c)
p=Path(__file__).parent/'native_tc.go';p.write_text('package main\nimport("encoding/binary";"errors";"slices")\n'+s[a:b]+'\n'+s[c:d])
