from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1697/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// Stage 2: analyse',a)
q=s[a:b]
i=q.index('\tvar histObjs []historyNamespaceObject')
r=q[i:]
q=q[:i]+'''	if o.mark==nil && obs==nil {
		steps,err=s.appendHistoryReachSteps(steps)
		if err!=nil{return reachabilityResult{},err}
	}else{
'''+r+'\t}\n\n'
s=s[:a]+'''// appendHistoryReachSteps stages tested 512-row blocks and flattens once.
func (s *Store) appendHistoryReachSteps(steps []reachStep)([]reachStep,error){
	s.mu.Lock()
	v,release,err:=s.nsHistoryView("")
	s.mu.Unlock()
	if err!=nil{return nil,err}
	defer release()
	const block=512
	var blocks [][]reachStep
	n:=0
	for v.next(){
		list,err:=v.value()
		if err!=nil{return nil,s.nsFailed(err)}
		bucket,key,_:=strings.Cut(string(v.key),"\\x00")
		for _,e:=range list{
			if n%block==0 {blocks=append(blocks,make([]reachStep,block))}
			blocks[len(blocks)-1][n%block]=reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256}
			n++
		}
	}
	if err:=s.nsFailed(v.err);err!=nil{return nil,err}
	if n==0{return steps,nil}
	out:=make([]reachStep,len(steps)+n)
	off:=copy(out,steps)
	for _,b:=range blocks{off+=copy(out[off:],b)}
	return out,nil
}

'''+q+s[b:]
p.write_text(s)
