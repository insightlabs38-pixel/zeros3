from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) remoteOffload(opt');b=s.index('// errOffloadShared',a)
q=s[a:b]
old='func (s *Store) remoteOffload(opt RemoteOffloadOptions) (RemoteOffloadReport, error) {'
assert q.count(old)==1
q=q.replace(old,old+'''
	return s.auditRemoteOffload(opt,nil)
}
type auditOffloadView struct{
	st *packState
	rr reachabilityResult
	owners map[int32]map[string]struct{}
}
func (s *Store) auditRemoteOffload(opt RemoteOffloadOptions, view *auditOffloadView) (RemoteOffloadReport,error) {''')
i=q.index('	observe := func(scope rootScope')
j=q.index('	rr, err := s.reachabilityScan',i)
obs=q[i:j].replace('observe := func','return func',1)
k=q.index('	if !rr.OK()',j)
q=q[:i]+'''	var rr reachabilityResult
	if view!=nil && !opt.Apply && !opt.online && st==view.st{
		rr,owners=view.rr,view.owners
	}else{
		rr,err=s.reachabilityScan(false,auditOffloadObserver(st,owners))
		if err!=nil{return rep,err}
	}
'''+q[k:]
extra='func auditOffloadObserver(st *packState,owners map[int32]map[string]struct{}) rootObserver {\n'+obs+'}\n\n'
p.write_text(s[:a]+extra+q+s[b:])
