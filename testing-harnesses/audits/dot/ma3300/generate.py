from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3297"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("\nvar ma3297On atomic.Bool")
s=s[:i]
s=s.replace('''        if want:=ma3297Watch.Load();want!=nil && *want==root{ma3297Opens.Add(1)}''','')
s=s.replace('ma3297Ahead','remoteCachedAhead')
old='''if remoteBodyCount.Load() > 0 {
\t\t\tif rs, err := remoteStoreFor(s.root); err == nil {
\t\t\t\trs.fills.settle()
\t\t\t}
\t\t}'''
assert s.count(old)==1
s=s.replace(old,'''if rs:=activeRemoteStore(s.root);rs!=nil{
            rs.fills.settle()
        }''')
anchor="func remoteStoreFor(root string) (*remoteStore, error) {"
assert s.count(anchor)==1
i=s.index("// remoteStoreFor returns")
s=s[:i]+'''// activeRemoteStore only observes initialized clients. A planner
// does not need to instantiate a client to use the default window,
// and an absent client cannot have background fills left to settle.
func activeRemoteStore(root string) *remoteStore {
    if v,ok:=remoteStores.Load(filepath.Clean(root));ok{return v.(*remoteStore)}
    return nil
}
func remoteCachedAhead(root string) int64 {
    if r:=activeRemoteStore(root);r!=nil{return r.aheadBytes()}
    return remoteAheadBytes
}

'''+s[i:]
assert 'ma3297' not in s
b.write_text(s)
