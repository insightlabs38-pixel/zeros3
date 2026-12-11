from pathlib import Path
r=Path(__file__).resolve().parent
s=(r/'src'/'zeros3.go').read_text()
a=s.index('func lzrcDecode(')
b=s.index('\n// ---- range encoder',a)
base=s[a:b]
base=base[:base.rindex('\n}')+2]
a=s.index('func (d *rcDec) direct(')
b=s.index('\nfunc (d *rcDec) tree',a)
direct=s[a:b]
x='''		var b uint32
		if d.code >= d.rng {
			d.code -= d.rng
			b = 1
		}'''
assert direct.count(x)==1
direct=direct.replace(x,'''		_, borrow := bits.Sub32(d.code,d.rng,0)
		b := borrow ^ 1
		d.code -= d.rng & (uint32(0)-b)''')
direct=direct.replace('func (d *rcDec) direct(', 'func (d *rcDec) ma1566Direct(')
bodies=[]
for arm in (1,2,3):
 t=base.replace('func lzrcDecode(',f'func ma1566Decode{arm}(',1)
 if arm&1:
  match='zero := uint32((int64(code) - int64(bound)) >> 63)'
  assert t.count(match)==2
  t=t.replace(match,'_, borrow := bits.Sub32(code, bound, 0)\n\t\t\t\t\tzero := uint32(0)-borrow')
 if arm&2:
  assert t.count('d.direct(')>0
  t=t.replace('d.direct(','d.ma1566Direct(')
 bodies.append(t)
(r/'src'/'ma1566_generated.go').write_text('package main\nimport "math/bits"\n'+direct+'\n'+'\n\n'.join(bodies)+'\n')
