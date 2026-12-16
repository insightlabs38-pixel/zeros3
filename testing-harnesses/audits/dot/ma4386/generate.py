from pathlib import Path
import subprocess,sys,tempfile
p,q,test,g,trial=map(Path,sys.argv[1:]);original=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4386-') as d:
 z=Path(d)/'a.go';subprocess.run([sys.executable,str(g),str(p),str(z),str(trial)],check=True);x=z.read_text()
a=x.index('func ma4358CreditLegacy(');b=x.index('func ma4358CreditIndexed(',a);c=x.index('\n}',b)+3
old=x[a:b]
logic=x[b:c].replace('func ma4358CreditIndexed(', 'func creditNativeReplicaChunks(')
i=original.index('func runNativeReplWindow(');j=original.index('// printNsReplicateSummary',i)
f=original[i:j]
key='credited := make(map[string]bool)';assert f.count(key)==1
f=f.replace(key,'owners := make(map[string]int)')
a=f.index('\t\t\tmine := make(map[string]bool)');b=f.index('\n\t\t}',a)
f=f[:a]+'\t\t\tcreditNativeReplicaChunks(owners,i+1,missing,request.Chunks,&result.Stats)'+f[b:]
q.write_text(original[:i]+f+logic+'\n'+original[j:])
test.write_text(old)
