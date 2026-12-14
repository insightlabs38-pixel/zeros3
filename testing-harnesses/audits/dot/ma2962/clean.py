from pathlib import Path
import sys
s,p=(Path(a).read_text() for a in sys.argv[1:3])
i,j=s.index("func unmarshalAuthRecord("),s.index("// ---- store-level state",s.index("func unmarshalAuthRecord("))
a,b=p.index("func unmarshalAuthRecord("),p.index("func ma2959OriginalDecode(")
s=s[:i]+p[a:b]+s[j:]
i,j=s.index("func (s *Store) agRegroupLocked("),s.index("// agUngroup writes")
w=s[i:j]
old="if r, err := unmarshalAuthRecord(data); err != nil || r.SHA != sha {"
assert w.count(old)==1
w=w.replace(old,"var record authRecord\n\t\tif err := decodeAuthRecord(data, &record, false); err != nil || record.SHA != sha {")
Path(sys.argv[3]).write_text(s[:i]+w+s[j:])
