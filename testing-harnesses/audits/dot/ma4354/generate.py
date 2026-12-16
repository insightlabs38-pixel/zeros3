from pathlib import Path
import subprocess,sys,tempfile
p,q,trial=map(Path,sys.argv[1:])
s=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4354-') as d:
    a=Path(d)/'a.go'
    subprocess.run([sys.executable,str(trial),str(p),str(a)],check=True)
    gen=a.read_text()
i=gen.index('// Replication only consumes');j=gen.index('func ma4338ListSourceObjects(',i)
projection=gen[i:j].replace('ma4338Object','replicationListObject').replace('ma4338Page','replicationListPage')
a=s.index('func listSourceObjects(');b=s.index('// printNsReplicateSummary',a)
f=s[a:b]
assert f.count('xmlContent')==17 and f.count('var result listBucketResult')==1
f=f.replace('xmlContent','replicationListObject').replace('var result listBucketResult','var result replicationListPage')
q.write_text(s[:a]+projection+f+s[b:])
