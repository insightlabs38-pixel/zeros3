from pathlib import Path
import sys
src,pristine,checks,control=map(Path,sys.argv[1:])
s=src.read_text();old=pristine.read_text();t=checks.read_text()
name='func (s *Store) ma4444PlaceRedoStock('
i=s.index(name);j=s.index('\n}',i)+3
redo=s[i:j];s=s[:i]+s[j:]
k=old.index('func (s *Store) placeClasses(');z=old.index('\n}',k)+3
baseline=old[k:z].replace('placeClasses(', 'ma4444PlaceClassesStock(').replace('s.placeRedo(st, tg)', 's.ma4444PlaceRedoStock(st, tg)')
control.write_text('package main\nimport ("log";"slices")\n'+redo+'\n\n'+baseline+'\n')
needle='len(tg.tr)==0 &&\n\t!placeClassVerify'
assert s.count(needle)==1
s=s.replace(needle,'''len(tg.tr)==0 && !placeClassVerify
	if quietAppend {
		// An additional old-snapshot lookup is not free on a persisted
		// or mapped locator. Keep the established route for those.
		nonResident:=func(ix *locIndex)bool{return ix.disk!=nil||ix.run!=nil}
		quietAppend=!slices.ContainsFunc(c.st.levels,nonResident)&&!slices.ContainsFunc(st.levels,nonResident)
	}''')
src.write_text(s)
t=t.replace('TestMA4444QuietAppendInvalidation','TestMA4446QuietAppendInvalidation').replace('MA4444','MA4446')
i=t.index('\n\t\t\t\tif arm == 0 {')
j=t.index('\n\t\t\t}',i)
t=t[:i]+'''
                var pr PlacementReport
                if arm==0{s.ma4444PlaceClassesStock(redundant,ord,tg,&pr)}else{s.placeClasses(redundant,ord,tg,&pr)}
                count+=pr.Classified'''+t[j:]
checks.write_text(t)
