from pathlib import Path
import sys
p,owner,qualified,stock,ref=map(Path,sys.argv[1:])
s=p.read_text();pristine=owner.read_text();checked=qualified.read_text();controls=stock.read_text()
def span(s, name):
 start=s.index('func (s *Store) '+name+'(');return start,s.index('\n}',start)+3
def fn(s,n):
 a,b=span(s,n);return s[a:b]
i,j=span(s,'ma4432PlaceRedoStock')
s=s[:i]+s[j:]
i,j=span(s,'placeClasses')
s=s[:i]+fn(checked,'placeClasses')+s[j:]
x='ordering *placementPreOrder\n}'
assert s.count(x)==1
s=s.replace(x,'ordering *placementPreOrder\n roster []int32\n}')
p.write_text(s)
stock.write_text(controls.replace('s.placeClasses(st, order, tg, pr)','s.ma4414PlaceClassesStock(st, order, tg, pr)')+'\n')
baseline=fn(pristine,'placeClasses').replace('placeClasses(', 'ma4414PlaceClassesStock(').replace('s.placeRedo(st, tg)','s.ma4432PlaceRedoStock(st, tg)')
ref.write_text('package main\nimport ("log";"slices")\n'+baseline+'\n\n'+fn(pristine,'placeRedo').replace('placeRedo(', 'ma4432PlaceRedoStock(')+'\n')
