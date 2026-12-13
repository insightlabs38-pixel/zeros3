from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
pairs=[('projectionIdentity','b := append([]byte("zeros3/projection/content/v1\\x00"), id.sha[:]...)',
        'var local [256]byte\n\tb := append(local[:0], "zeros3/projection/content/v1\\x00"...)\n\tb = append(b, id.sha[:]...)'),
       ('projectionEntryDigest','buf := append([]byte("zeros3/projection/entry/v1\\x00"), boundary[:]...)',
        'var local [256]byte\n\tbuf := append(local[:0], "zeros3/projection/entry/v1\\x00"...)\n\tbuf = append(buf, boundary[:]...)')]
stock=[]
for name,old,new in pairs:
    a=s.index('func '+name+'(');b=s.index('\n}\n',a)+3
    v=s[a:b]
    assert v.count(old)==1,(name,old,v)
    stock.append(v.replace('func '+name+'(', 'func ma2684Old'+name+'('))
    s=s[:a]+v.replace(old,new)+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("crypto/sha256";"encoding/binary")\n'+'\n'.join(stock))
