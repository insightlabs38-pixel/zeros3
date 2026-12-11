from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('\n\tvar uploads []*multipartUpload',a)
q=s[a:b]
i=q.index('\tvar curObjs []namespaceObject')
r=q[i:]
q=q[:i]+'''	if ma1686Trial && o.mark==nil && obs==nil {
		steps,err=s.ma1686CurrentSteps()
		if err!=nil{return reachabilityResult{},err}
	}else {
'''+r+'''	}
'''
s=s[:a]+'''var ma1686Trial bool

func (s *Store) ma1686CurrentSteps() ([]reachStep,error) {
	s.mu.Lock()
	v,release,err:=s.nsObjectView("")
	// Buckets and the pinned view represent the same instant.
	hint:=0
	for _,b:=range s.buckets{if b.count>0 && b.count<=math.MaxInt-hint {hint+=b.count}}
	s.mu.Unlock()
	if err!=nil {return nil,err}
	defer release()
	var steps []reachStep
	if hint>0{steps=make([]reachStep,0,hint)}
	for v.next(){
		e,err:=v.value()
		if err!=nil{return nil,s.nsFailed(err)}
		bucket,key,_:=strings.Cut(string(v.key),"\\x00")
		steps=append(steps,reachStep{kind:stepManifest,scope:scopeCurrent,bucket:bucket,key:key,uuid:e.manifestUUID,sha:e.manifestSHA256,size:e.size})
	}
	return steps,s.nsFailed(v.err)
}

'''+q+s[b:]
p.write_text(s)
