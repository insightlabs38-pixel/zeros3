"""Lab: bound the duplicate validation work when age certificates keep failing late."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3367/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (s *Store) walkHistoryPruneRows(")
j=s.index("\n// buildPruneFrames",i)
v=s[i:j]
q='''    var raw [36]byte
    scratch:=raw[:0]'''
assert v.count(q)==1
v=v.replace(q,'''    var raw [36]byte
    scratch:=raw[:0]
    adaptive:=ma3369Adaptive.Load()
    streak,cooldown,probed,skipped:=0,0,0,0
    if ma3367Age.Load(){defer func(){
        ma3369Probed.Store(int64(probed))
        ma3369Skipped.Store(int64(skipped))
    }()}''')
q='''        if ma3367Age.Load()&&v.from<0&&cutoff!=nil{
            n,tmp,ok:=ma3367ProtectedAge(v.payload,v.base.t.g.strs,*cutoff,scratch)
            scratch=tmp
            if ok{add(key,nil,n);continue}
        }'''
assert v.count(q)==1
v=v.replace(q,'''        if ma3367Age.Load()&&v.from<0&&cutoff!=nil{
            if adaptive&&cooldown>0 {
                cooldown--
                skipped++
            }else{
                probed++
                n,tmp,ok,seen:=ma3367ProtectedAge(v.payload,v.base.t.g.strs,*cutoff,scratch)
                scratch=tmp
                if adaptive&&!ok&&seen>max(2,n/2){
                    streak++
                    if streak>=3 {cooldown=16}
                }else{streak=0}
                if ok{add(key,nil,n);continue}
            }
        }''')
s=s[:i]+v+s[j:]
i=s.index("func ma3367ProtectedAge(")
v=s[i:]
assert v.count(")(int,[]byte,bool){")==1
v=v.replace(")(int,[]byte,bool){",")(int,[]byte,bool,int){")
q='''	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return 0, scratch, false
	}
	for range n {'''
assert v.count(q)==1
# Invalid count cannot be an expensive miss. Valid counts fit in int.
v=v.replace(q,'''	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return 0, scratch, false,0
	}
	seen:=0
	for range n {
        seen++''')
v=v.replace("return 0, scratch, false\n","return int(n), scratch, false,seen\n")
v=v.replace("return 0,scratch,false}","return int(n),scratch,false,seen}")
v=v.replace("return 0,scratch,false //","return int(n),scratch,false,seen //")
v=v.replace("return int(n), scratch, true","return int(n), scratch, true,seen")
s=s[:i]+v+"\nvar ma3369Adaptive atomic.Bool\nvar ma3369Probed,ma3369Skipped atomic.Int64\n"
b.write_text(s)
