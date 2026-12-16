from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace('TestMA4426RealPackOrder','TestMA4428RealPackOrder').replace('MA4426','MA4428')
s=s.replace('for j := range 24','for j := range 280').replace('put(24)','put(280)').replace('len(st.packs) < 16','len(st.packs) < 256')
s=s.replace('cache := new(cache4420)','g:=newLiveGraph(0);tg:=&tierTargets{g:g}')
s=s.replace('st := s.packSnap()', 'st := s.packSnap()\n s.graph=g')
x='want := planOrder4420(st, shown, chosen)'
assert s.count(x)==1
s=s.replace(x,'want := planOrder4420(st, shown, chosen)')
old='''if got := cache.order(st, shown, chosen); !reflect.DeepEqual(got, want) {
					t.Fatal("pack order changed", label, n, len(want), len(got))
				}'''
assert s.count(old)==1
s=s.replace(old,'''got,c:=s.placementOrders(st,shown,chosen,tg)
                if !reflect.DeepEqual(got,want) {t.Fatal("pack order changed",label,n,len(want),len(got))}
                if n==0 && (c==nil||c.ambiguous||len(c.slots)<256){t.Fatal("did not instantiate guarded real roster",label)}
                if r:=s.place;r!=nil&&st==r.st&&r.g==g&&r.ordering!=nil&&c!=r.ordering{t.Fatal("reconstructed identical ordering",label)}
                s.place=&placeCache{st:st,g:g,ordering:c}''')
p.write_text(s)
