from pathlib import Path
import sys
src, test, baseline = map(Path,sys.argv[1:])
s=src.read_text()
a=s.index('func (s *Store) maintSelectPlacement(');b=s.index('\n}',a)+3
baseline.write_text('package main\nimport("cmp";"slices";"fmt";"time")\n'+s[a:b].replace('maintSelectPlacement(', 'ma4430PlacementStock(')+'\n')
t=test.read_text().replace('TestMA4416RealPlacementRoster','TestMA4430PlacementOrdering').replace('MA4416','MA4430')
t=t.replace('for j := range 24','for j := range 280').replace('put(24)','put(280)').replace('len(order) < 12','len(order) < 256')
i=t.index('\n\t\tprior := s.place')
j=t.index('\n\t}',i)
new='''
		prior:=s.place
		var flips map[[32]byte]struct{}
		if tg.g!=nil{flips=tg.g.flipP}
		var a,b MaintReport
		a.Placement=&PlacementReport{}
		b.Placement=&PlacementReport{}
		held:=map[[2]string]bool{}
		usages:=s.maintPackUsages(st,rr.liveSet())
		var selected []packUsage
		for j,u:=range usages{
			if j%13==1{held[[2]string{u.Tier,u.ID}]=true}
			if j%17==1{selected=append(selected,u)}
		}
		opt.MaxSourcePacks=64
		opt.MaxRewriteBytes=40<<20
		want,e:=s.ma4430PlacementStock(ep,tg,held,append([]packUsage(nil),selected...),opt,&a);ok4416(t,e)
		s.place=prior;if tg.g!=nil{tg.g.flipP=flips}
		got,e:=s.maintSelectPlacement(ep,tg,held,append([]packUsage(nil),selected...),opt,&b);ok4416(t,e)
		x,y:=*a.Placement,*b.Placement
		x.ClassifyMicros,y.ClassifyMicros=0,0
		if !reflect.DeepEqual(x,y)||!reflect.DeepEqual(want,got)||a.RewriteSourceBytes!=b.RewriteSourceBytes{
			t.Fatal("placement output changed",label,len(want),len(got),x.Classified,y.Classified)
		}
		if label=="quiet"{
			if s.place==nil||s.place.ordering==nil||s.place.ordering.ambiguous{t.Fatal("real ordering cache missing",label)}
			if prior==nil||prior.ordering==nil||s.place.ordering!=prior.ordering{t.Fatal("real ordering rebuilt while quiet",label)}
		}
		t.Logf("MA4430 %s roster=%d classified=%d selected=%d",label,len(order),b.Placement.Classified,len(got))
'''
t=t[:i]+new+t[j:]
m=t.index('\nfunc (s *Store) placeClassesFresh4416(');t=t[:m]+'\n'
test.write_text(t)
