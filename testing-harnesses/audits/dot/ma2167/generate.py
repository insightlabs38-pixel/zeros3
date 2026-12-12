from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func unmarshalAuthRecord(');b=s.index('// ---- store-level state',a);q=s[a:b]
old='var psum int64'
assert q.count(old)==1
q=q.replace(old,'''// The count and minimum encoded bytes have already been checked.
    // Bound eager capacity to an ordinary group-sized record.
    if np > 1 && np <= uint64(agTargetBytes)/33 {
        r.Pieces = make([]authPiece,0,np)
    }
    var psum int64''')
p.write_text(s[:a]+q+s[b:])
