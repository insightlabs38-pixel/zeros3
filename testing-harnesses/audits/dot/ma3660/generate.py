from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3654/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='''	var groups []picked
	total := 0'''
# Input is intentionally ungofmted by the MA3654 transform.
p=p.replace('total := 0','total:=0')
assert s.count(p)==1
s=s.replace(p,'''	var groups []picked
	var stable [16]picked
	limit:=0
	before:=res
	if ma3654PlannerMode>=3 && len(snap)>=128 {
		groups=stable[:0]
		limit=16
		if ma3654PlannerMode==4 {limit=min(256,max(limit,len(snap)/32))}
	} else if ma3654PlannerMode>=3 {
		return ma3622CollectOwnedHistory(snap,keep,cutoff,res)
	}
	total:=0''',1)
p='''		if len(selected)>0 {groups=append(groups,picked{key,selected});total+=len(selected)}'''
assert s.count(p)==1
s=s.replace(p,'''		if len(selected)>0 {
			if limit!=0&&len(groups)==limit { return ma3622CollectOwnedHistory(snap,keep,cutoff,before) }
			groups=append(groups,picked{key,selected})
			total+=len(selected)
		}''',1)
b.write_text(s)
