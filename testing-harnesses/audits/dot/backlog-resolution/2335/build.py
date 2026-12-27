from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func unmarshalRepRoot(');j=s.index('\n}',i)+2
old=s[i:j]
new=old.replace(', Descs: map[[32]byte]*repDesc{}','',1)
marker='\tvar prev [32]byte\n'
assert marker in new
new=new.replace(marker,'''    // The serialized descriptor count has already been checked against
    // the containing frame. A bounded hint avoids repeated map growth
    // on larger actual roots without committing an unbounded allocation.
    if nd > 8 {
        r.Descs = make(map[[32]byte]*repDesc, int(min(nd,1024)))
    } else {
        r.Descs = map[[32]byte]*repDesc{}
    }
'''+marker,1)
assert old!=new and 'Descs:' not in new
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"encoding/binary";"fmt";"hash/crc32")\n'+old.replace('unmarshalRepRoot(', 'stockUnmarshalRepRoot2335(',1)+'\n')
