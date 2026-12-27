from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
def extract(name):
 a=s.index('func (x *dwDcoreIndex) '+name+'(')
 b=s.index('\n}',a)+2
 return s[a:b]
best=extract('bestNear')
match=extract('MatchLocal')
assert 'slot = (slot + 1) & x.tmask' in best
a=best.replace('bestNear(', 'bestNearSpan2402(',1)
old='''for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.table[slot]
		if e == 0 {
			break
		}'''
new='''for remaining := x.p.MaxProbe; remaining > 0; {
        count := min(remaining, len(x.table)-int(slot))
        for _, e := range x.table[int(slot):int(slot)+count] {
            if e == 0 { return }'''
assert old in a
a=a.replace(old,new,1)
a=a.replace('		slot = (slot + 1) & x.tmask\n	}', '''        }
        remaining -= count
        slot = 0
    }''',1)
b=best.replace('bestNear(', 'bestNearDeferred2402(',1)
old='''b, o := x.locate(v)
			f, bk, ok := dc.get(v-int64(i), i)
			if !ok {'''
new='''var b int
            var o int64
            f, bk, ok := dc.get(v-int64(i), i)
            if !ok {
                b,o=x.locate(v)'''
assert old in b
b=b.replace(old,new,1)
b=b.replace('if sc > score {','if sc > score {\n                    if ok { b,o=x.locate(v) }',1)
c=best.replace('bestNear(', 'bestNearCount2402(',1)
c=c.replace('dc *dwDcore_diags)', 'dc *dwDcore_diags, metrics *probeCount2402)',1)
c=c.replace('e := x.table[slot]','e := x.table[slot]\n        metrics.probes++',1)
c=c.replace('if e == 0 {','if e == 0 {\n            metrics.empty++',1)
c=c.replace('if e>>dwDcore_posBits == tag {','if e>>dwDcore_posBits == tag {\n            metrics.tags++',1)
c=c.replace('if !ok {','if ok {metrics.cached++}\n            if !ok {',1)
c=c.replace('if f >= x.p.Window {','if f >= x.p.Window {\n                    metrics.verified++',1)
ma=match.replace('MatchLocal(', 'MatchSpan2402(',1).replace('.bestNear(','.bestNearSpan2402(')
mb=match.replace('MatchLocal(', 'MatchDeferred2402(',1).replace('.bestNear(','.bestNearDeferred2402(')
mc=match.replace('MatchLocal(t []byte, loc int)', 'MatchCount2402(t []byte, loc int, metrics *probeCount2402)',1).replace('.bestNear(','.bestNearCount2402(').replace('loc, &dc)', 'loc, &dc, metrics)')
assert '.bestNearCount2402(' in mc and 'loc, &dc, metrics)' in mc
out.write_text('package main\n type probeCount2402 struct {probes,empty,tags,cached,verified uint64}\n'+'\n'.join([a,b,c,ma,mb,mc])+'\n')
