from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func TestMA3870ActualVictimGeometry(')
j=s.index('for fixture := range 2 {',i)
s=s[:i]+s[i:j].replace('TestMA3870ActualVictimGeometry','TestMA3890VictimApply')+s[j:]
s=s.replace('func TestMA3890VictimApply(t *testing.T) {','var ma3890Mode int\n\nfunc TestMA3890VictimApply(t *testing.T) {')
s=s.replace('defer func() { smallObjectSegments = old }()', 'defer func() { smallObjectSegments = old;ma3890Mode=0 }()')
x='''	for fixture := range 2 {
		t.Run(fmt.Sprintf("fixture-%d", fixture), func(t *testing.T) {'''
assert s.count(x)==1
s=s.replace(x,'''    type outcome struct{ source,stage,net,after int64 }
    for fixture := range 2 {
      for _,budget:=range []int64{80<<10,88<<10,112<<10,152<<10}{
        var pair [2]outcome
        for arm:=range 2{
		t.Run(fmt.Sprintf("fixture-%d-budget-%d-arm-%d", fixture,budget,arm), func(t *testing.T) {
          ma3890Mode=0''')
i=s.index('var arb MaintReport');j=s.index('opt := b4Opts()',i)
s=s[:i]+'''var pre MaintReport
           ma3890Mode=arm
           chosen:=selectMaintRewriteBytes(slices.Clone(cand),budget,&pre)
           source,stage,net,_:=ma3870Price(chosen)
           if source>budget||source!=pre.RewriteSourceBytes {t.Fatal("source budget")}
           before:=s.packSnap()
           var oldBytes int64
           for i,p:=range before.packs{if !before.isGone(uint32(i)){oldBytes+=p.size}}
'''+s[j:]
s=s.replace('opt.MaxRewriteBytes = 96 << 10','opt.MaxRewriteBytes = budget\n           opt.Compress=false')
x='t.Logf("MA3870 exact: fixture %d native shadow geometry and reopened survivors", fixture)'
assert s.count(x)==1
s=s.replace(x,'''s2:=b4OpenMaint(t,dir)
            snap:=s2.packSnap()
            var after int64
            for i,p:=range snap.packs{if !snap.isGone(uint32(i)){after+=p.size}}
            mustOK(t,s2.Close())
            t.Logf("MA3890 price fixture=%d budget=%d arm=%d source=%d stage=%d estimated=%d before=%d after=%d physical-write=%d",fixture,budget,arm,source,stage,net,oldBytes,after,rep.BytesWritten)
            pair[arm]=outcome{source,stage,net,after}
''')
s=s.rstrip()
if s.endswith('}\n}'):
 s=s[:-3]+'''  }
        if pair[1].stage>pair[0].stage || pair[1].net<pair[0].net {t.Fatal("exchange missed Pareto guard")}
        t.Logf("MA3890 exact: fixture %d budget %d both reopened survivor sets",fixture,budget)
      }
    }
}'''
else:
 raise RuntimeError(s[-120:])
b.write_text(s+'\n')
