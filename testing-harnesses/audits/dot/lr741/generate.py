from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2467/phases.py',str(p)],check=True)
s=p.read_text()
x='func (s *Store) runWhole(tbl *digestTable, ms []wholeMember, p *wholePlan, workers int, report func(j int, kind, detail string)) {'
assert s.count(x)==1
s=s.replace(x,'var lr741Fresh,lr741Uses atomic.Uint64\n\n'+x+'\n\tlr741Fresh.Add(uint64(len(p.reads)));lr741Uses.Add(uint64(len(p.seqM)))')
p.write_text(s)
