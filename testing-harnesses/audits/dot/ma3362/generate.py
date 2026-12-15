"""Extract only the measured ordered, validated count-only arm."""
from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as d:
    p=Path(d)/"experiment.go"
    subprocess.run([sys.executable,str(root/"ma3354/generate.py"),str(a),str(p)],check=True)
    trial=p.read_text()
s=a.read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('\n// buildPruneFrames',i)
v=trial[trial.index('func (s *Store) ma3355CountOnlyPlan('):]
q='''        return s.ma3347HistoryRows(bucket,prefix,only,func(key []byte,l []*historyVersionEntry){add(key,l,len(l))})'''
assert v.count(q)==1
v=v.replace(q,'''        if !strings.HasPrefix(only,prefix){return nil}
        s.mu.Lock()
        l,err:=s.histFind(bucket,only)
        s.mu.Unlock()
        if err==nil&&len(l)>0{add([]byte(only),l,len(l))}
        return err''')
v=v.replace("ma3355CountOnlyPlan","PlanHistoryPrune",1)
v=v.replace("ma3355HistoryRows","walkHistoryPruneRows")
v=v.replace("ma3355Protected","countProtectedHistoryRow")
s=s[:i]+v+"\n"+s[j:]
b.write_text(s)
