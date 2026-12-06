import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text();a=s.index("func repDXwalkInsns(");z=s.index("\n// Port source:",a);f=s[a:z]
old='''		w := u16(i)
		op := int(w & 0xff)
		if op == 0 && w != 0 { // pseudo payload'''
new='''		op := int(code[2*i])
		if op == 0 && code[2*i+1] != 0 { // pseudo payload
			w := u16(i)'''
assert f.count(old)==1
f=f.replace(old,new)
old='''		for k := 0; k < 2; k++ {
			if oi.space[k] != repDXSpNone {
				if err := fn(i+int(oi.pos[k]), oi.space[k], oi.wide && k == 0); err != nil {
					return err
				}
			}
		}'''
new='''		if oi.space[0] != repDXSpNone {
			if err := fn(i+int(oi.pos[0]), oi.space[0], oi.wide); err != nil { return err }
		}
		if oi.space[1] != repDXSpNone {
			if err := fn(i+int(oi.pos[1]), oi.space[1], false); err != nil { return err }
		}'''
assert f.count(old)==1
f=f.replace(old,new)
Path(sys.argv[2]).write_text(s[:a]+f+s[z:])
