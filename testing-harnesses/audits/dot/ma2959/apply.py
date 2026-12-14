"""Generate the test-only borrowed validator using the same parser."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("func unmarshalAuthRecord("),s.index("// ---- store-level state",s.index("func unmarshalAuthRecord("))
w=s[i:j]
original=w.replace("func unmarshalAuthRecord(", "func ma2959OriginalDecode(", 1)
assert w.count("r := &authRecord{Form: body[5], Depth: body[6]}")==1
w=w.replace("func unmarshalAuthRecord(b []byte) (*authRecord, error) {","""func unmarshalAuthRecord(b []byte) (*authRecord, error) {
	var r authRecord
	if e := decodeAuthRecord(b,&r,true); e != nil {return nil,e}
	return &r,nil
}

// Validation-only decoding preserves all shape checks without retaining the
// decoded arrays. Representation roots still go through the full validator.
func decodeAuthRecord(b []byte,r *authRecord, keep bool) error {""")
a,b=w.split("func decodeAuthRecord",1)
b=b.replace("return nil, ","return ").replace("return r, nil","return nil")
b=b.replace("r := &authRecord{Form: body[5], Depth: body[6]}","r.Form,r.Depth=body[5],body[6]")
b=b.replace("r.Sketch = append(r.Sketch, binary.LittleEndian.Uint64(body[pos:]))","if keep { r.Sketch = append(r.Sketch, binary.LittleEndian.Uint64(body[pos:])) }")
b=b.replace("r.Bases = append(r.Bases, x)","if keep {r.Bases = append(r.Bases, x)}").replace("r.Pieces = append(r.Pieces, p)","if keep {r.Pieces = append(r.Pieces, p)}")
b=b.replace("len(r.Bases)", "nb").replace("len(r.Pieces)", "np")
s=s[:i]+a+"func decodeAuthRecord"+b+original+s[j:]
i,j=s.index("func (s *Store) agRegroupLocked("),s.index("// agUngroup writes")
w=s[i:j]
original=w.replace("func unmarshalAuthRecord(", "func ma2959OriginalDecode(", 1)
p="""		if r, err := unmarshalAuthRecord(data); err != nil || r.SHA != sha {
			continue // a corrupt file stays where verify reports it
		}"""
assert w.count(p)==1
w=w.replace(p,"""		if ma2959Check.Load() {
			var checked authRecord
			if e:=decodeAuthRecord(data,&checked,false); e!=nil || checked.SHA!=sha {
				continue
			}
		} else if r, e:=ma2959OriginalDecode(data); e!=nil || r.SHA!=sha {
			continue // a corrupt file stays where verify reports it
		}""")
s=s[:i]+"var ma2959Check atomic.Bool\n\n"+w+s[j:]
Path(sys.argv[2]).write_text(s)
