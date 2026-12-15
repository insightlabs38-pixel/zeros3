from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (t *exeTables) exeRestore(')
hi=s.index('// exeUnitTable',lo)
p=s[lo:hi]
x='''		if t.except[r.off+slot] {
			i++
			continue
		}
		va, ok := t.units[v]'''
assert p.count(x)==1
p=p.replace(x,'''		if ma3798Count{ma3798Candidate++}
		if !ma3798Delayed{
			if ma3798Count{ma3798Probes++}
			if t.except[r.off+slot]{
				if ma3798Count{ma3798Exceptions++}
				i++
				continue
			}
		}
		va, ok := t.units[v]''')
x='''		binary.LittleEndian.PutUint32(s, uint32(int32(int64(va)-int64(r.va+uint64(slot)+4+uint64(bias)))))'''
assert p.count(x)==1
p=p.replace(x,'''		if ma3798Delayed{
			if ma3798Count{ma3798Probes++}
			if t.except[r.off+slot]{
				if ma3798Count{ma3798Exceptions++}
				i++
				continue
			}
		}
'''+x)
b.write_text(s[:lo]+p+s[hi:])
