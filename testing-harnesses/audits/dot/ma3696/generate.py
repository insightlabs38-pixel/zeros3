from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3678/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='''	if ma3678SparseHead && span>0 && span <= window/32 && window >= 1<<20 {
		bits:=uint(5)
		for int64(1)<<bits<2*span {bits++}
		m.sparseBits=bits
		m.sparse=make([]uint64,1<<bits)
		ma3678Routed.Add(1)
	} else {
		m.head=make([]uint32,1<<hb)
	}'''
assert s.count(x)==1
s=s.replace(x,'''	if ma3678SparseHead && span>0 && window>=1<<20 && span<=1<<20 {
		bits:=uint(5)
		for int64(1)<<bits<2*span {bits++}
		if uint64(8)<<bits <= uint64(2)<<hb {
			m.sparseBits=bits
			m.sparse=make([]uint64,1<<bits)
			ma3678Routed.Add(1)
		}
	}
	if m.sparse==nil {m.head=make([]uint32,1<<hb)}''')
b.write_text(s)
