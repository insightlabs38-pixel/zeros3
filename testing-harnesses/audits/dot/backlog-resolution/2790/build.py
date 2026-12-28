from pathlib import Path
s=Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('func agReadSeal(')
b=s.index('\n// agScan',a)
f=s[a:b].replace('func agReadSeal(', 'func agReadSealSized2790(',1)
old='p = p[k:]\n\tprev := int64(agHeaderLen)'
assert old in f
f=f.replace(old,'''p = p[k:]
	// This is a bounded capacity hint, not a new format limit. The existing
	// checked count bounds it by the actual verified seal payload length.
	if cnt > 0 {
		ents = make([]agEnt, 0, int(cnt))
	}
	prev := int64(agHeaderLen)''',1)
Path('studies/2790/stock_oracle_test.go').write_text('package main\nimport("os";"encoding/binary")\n'+f)
