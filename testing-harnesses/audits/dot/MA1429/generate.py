from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1428/src/zeros3.go').read_text()
a='var ma1428UseWatermark atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar ma1429Rotate atomic.Bool')
a='maintRawSaving map[[2]string]rawSample'
assert s.count(a)==1
s=s.replace(a,'rawProbeResume [2]string // scratch cursor, guarded by maintMu\n '+a)
i=s.index('func (s *Store) maintScreenRaw(')
j=s.index('// The byte mode prices',i)
x=s[i:j]
a='var keep []packUsage\n\tfor _, u := range raw {'
assert x.count(a)==1
x=x.replace(a,'''var keep []packUsage
    var next [2]string
    var chosen []bool
    start:=0
    if ma1429Rotate.Load() {
        for i,u:=range raw{
            if s.rawProbeResume==([2]string{u.Tier,u.ID}){start=i;break}
        }
        // A rotated probe order must not change the surviving candidates'
        // order or their downstream stable tie breaks.
        if start!=0{chosen=make([]bool,len(raw))}
    }
    for k:=range raw {
        i:=k+start
        if i>=len(raw){i-=len(raw)}
        u:=raw[i]''')
a='''			if errors.Is(err, errRawSampleBudget) {
				rep.PacksDeferred++'''
assert x.count(a)==1
x=x.replace(a,'''			if errors.Is(err, errRawSampleBudget) {
                if next==([2]string{}){next=id}
				rep.PacksDeferred++''')
a='''			keep = append(keep, u)
			continue'''
assert x.count(a)==1
x=x.replace(a,'''            if chosen!=nil {chosen[i]=true;raw[i].gain=u.gain} else {keep=append(keep,u)}
			continue''')
a='rep.RawProbeBytes += r.read'
assert x.count(a)==1
x=x.replace(a,'''if ma1429Rotate.Load(){s.rawProbeResume=next}
    for i,yes:=range chosen{if yes{keep=append(keep,raw[i])}}
    rep.RawProbeBytes += r.read''')
s=s[:i]+x+s[j:]
(p/'src/zeros3.go').write_text(s)
