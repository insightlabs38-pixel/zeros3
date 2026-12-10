from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type repPQcutter struct {')
b=s.index('// Node fan-out',a)
q=s[a:b]
q=q.replace('type repPQcutter struct {','type repPQcutter struct {\n inv, cutoff uint32\n rotate int\n modeAudit int64',1)
o='return repPQcutter{mode: o.Cut, min: t / 4, max: 4 * t, p: max(t*3/4, 1), fixed: max(o.FixedCount, 1)}'
n='''c:=repPQcutter{mode: o.Cut, min: t / 4, max: 4 * t, p: max(t*3/4, 1), fixed: max(o.FixedCount, 1),modeAudit:ma1079Mode.Load()}
    if c.modeAudit&1!=0&&c.p<=uint64(^uint32(0)){
      d:=uint32(c.p)
      shift:=bits.TrailingZeros32(d)
      odd:=d>>shift
      inv:=odd
      for k:=0;k<5;k++ {inv*=2-odd*inv}
      c.inv,c.cutoff,c.rotate=inv,^uint32(0)/d,-shift
    }
    return c'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''	for _, b := range rec {
		c.h = c.h<<1 + repPQgear[b]
		pos++
		if pos >= c.min && uint64(uint32(c.h>>32))%c.p == 0 {
			pending = true
		}
	}'''
n='''    if c.modeAudit&2!=0&&pos<c.min {
       // Before the warm floor the candidate predicate is never evaluated.
       skip:=int(min(uint64(len(rec)),c.min-pos-1))
       for _,b:=range rec[:skip]{c.h=c.h<<1+repPQgear[b]}
       pos+=uint64(skip)
       rec=rec[skip:]
    }
    if c.inv!=0 {
      for _,b:=range rec {
        c.h=c.h<<1+repPQgear[b]
        pos++
        if pos>=c.min&&bits.RotateLeft32(uint32(c.h>>32)*c.inv,c.rotate)<=c.cutoff{pending=true}
      }
    }else{'''+o+'''
    }'''
assert q.count(o)==1
s=s[:a]+q.replace(o,n,1)+s[b:]
(p/'src'/'zeros3.go').write_text(s)
