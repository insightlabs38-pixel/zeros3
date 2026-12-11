from pathlib import Path
r=Path(__file__).resolve().parent
s=(r/'src'/'zeros3.go').read_text()
a=s.index('func lzrcDecode(')
b=s.index('\n// ---- range encoder',a)
base=s[a:b]
q='''			probs := p.lit[0x300*(prev>>(8-lzrcLitBits)):][:0x300]'''
assert base.count(q)==1
base=base.replace(q,'''			*mask |= uint32(1) << (prev >> (8-lzrcLitBits))
'''+q)
base=base.replace('func lzrcDecode(','func ma1569InspectDecode(',1).replace('m *lzrcModel) error','m *lzrcModel, mask *uint32) error',1)
(r/'src'/'ma1569_generated.go').write_text('package main\n'+base)
