from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1686/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// Stage 2: analyse',a)
q=s[a:b]
i=q.index('\tvar histObjs []historyNamespaceObject')
r=q[i:]
q=q[:i]+'''	if ma1692History && o.mark==nil && obs==nil {
		steps,err=s.ma1692AppendHistory(steps)
		if err!=nil{return reachabilityResult{},err}
	}else{
'''+r+'\t}\n\n'
s=s[:a]+'''var ma1692History bool

func (s *Store) ma1692AppendHistory(steps []reachStep) ([]reachStep,error){
	s.mu.Lock()
	v,release,err:=s.nsHistoryView("")
	s.mu.Unlock()
	if err!=nil{return nil,err}
	defer release()
	for v.next(){
		list,err:=v.value()
		if err!=nil{return nil,s.nsFailed(err)}
		bucket,key,_:=strings.Cut(string(v.key),"\\x00")
		for _,e:=range list{
			steps=append(steps,reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256})
		}
	}
	return steps,s.nsFailed(v.err)
}

'''+q+s[b:]
p.write_text(s)
