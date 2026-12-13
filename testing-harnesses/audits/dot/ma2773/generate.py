"""Add a bounded temporary decoder destination; retain every parser check."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func unmarshalAuthRecord(")
b=s.index("\n}\n",a)+3
v=s[a:b]
sig,body=v.split("\n",1)
new="""	return unmarshalAuthRecordReuse(b,nil)
}

// The optional destination is inspect-only. The caller consumes the fields
// before another use and must not retain aliasing slices.
func unmarshalAuthRecordReuse(b []byte, dst *authRecord) (*authRecord,error) {
"""
x="""	r := &authRecord{Form: body[5], Depth: body[6]}"""
assert body.count(x)==1
body=body.replace(x,"""	r := dst
	var reusable []authPiece
	if r == nil {
		r = &authRecord{}
	} else {
		if cap(r.Pieces) <= 1024 {
			reusable = r.Pieces[:0]
		}
		*r = authRecord{}
	}
	r.Form, r.Depth = body[5], body[6]""")
x="""	var psum int64
	for i := uint64(0); i < np; i++ {"""
assert body.count(x)==1
body=body.replace(x,"""	var psum int64
	if np > 0 && np <= 1024 {
		r.Pieces = reusable
	}
	for i := uint64(0); i < np; i++ {""")
s=s[:a]+sig+"\n"+new+body+s[b:]
a=s.index("func (s *Store) agVerify(")
b=s.index("\n}\n",a)+3
v=s[a:b]
x="""	var scratch []byte"""
assert v.count(x)==1
v=v.replace(x,"""	var scratch []byte
	var decoded authRecord
	reuseRecords := ma2766VerifyMode == "decode" || ma2766VerifyMode == "both"
""")
x='(ma2766VerifyMode == "direct" || ma2766VerifyMode == "reuse")'
assert v.count(x)==1
v=v.replace(x,'(ma2766VerifyMode == "direct" || ma2766VerifyMode == "reuse" || ma2766VerifyMode == "both")')
x="""			r, err := unmarshalAuthRecord(b[e.loc.off+9 : e.loc.off+e.loc.n-4])"""
assert v.count(x)==1
v=v.replace(x,"""			var dst *authRecord
			if reuseRecords {
				dst = &decoded
			}
			r, err := unmarshalAuthRecordReuse(b[e.loc.off+9 : e.loc.off+e.loc.n-4],dst)""")
s=s[:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
