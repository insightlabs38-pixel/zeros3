from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type repPQCutMode ')
b=s.index('// Node fan-out',a)
q=s[a:b]
q=q.replace('type repPQcutter struct {','type repPQcutter struct {\n mul uint64\n inv, cutoff uint32\n rotate int\n variant int',1)
o='return repPQcutter{mode: o.Cut, min: t / 4, max: 4 * t, p: max(t*3/4, 1), fixed: max(o.FixedCount, 1)}'
n='''c:=repPQcutter{mode: o.Cut, min: t / 4, max: 4 * t, p: max(t*3/4, 1), fixed: max(o.FixedCount, 1),variant:o.Variant}
    if c.variant!=0&&c.p<=uint64(^uint32(0)){
      if c.variant==1 {c.inv,c.cutoff,c.rotate=inverse(uint32(c.p))}
      if c.variant==2 {c.mul=^uint64(0)/c.p+1}
    }
    if c.p>uint64(^uint32(0)){c.variant=0}
    return c'''
assert q.count(o)==1
q=q.replace(o,n)
a=q.index('\tfor _, b := range rec {')
b=q.index('\tc.cur = pos',a)
part=q[a:b]
o='uint64(uint32(c.h>>32))%c.p == 0'
assert part.count(o)==1
m=''
for k,x in [(1,'bits.RotateLeft32(uint32(c.h>>32)*c.inv,c.rotate)<=c.cutoff'),
            (2,'uint64(uint32(c.h>>32))*c.mul <= c.mul-1'),
            (3,'uint32(c.h>>32)%3072 == 0'),
            (4,'uint32(c.h>>32)%6144 == 0'),
            (5,'uint32(c.h>>32)%24576 == 0')]:
 m+=f'case {k}:\n'+part.replace(o,x)
q=q[:a]+f'switch c.variant{{{m}default:\n'+part+'}\n'+q[b:]
helper='''type repPQOptions struct{Target,FixedCount,Variant int; Cut repPQCutMode}
func inverse(d uint32)(uint32,uint32,int){
 shift:=bits.TrailingZeros32(d)
 odd:=d>>shift
 inv:=odd
 for k:=0;k<5;k++{inv*=2-odd*inv}
 return inv,^uint32(0)/d,-shift
}
'''
(p/'src'/'cutter.go').write_text('package lr407\nimport "math/bits"\n'+helper+q)
