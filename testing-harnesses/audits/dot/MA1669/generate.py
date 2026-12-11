from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (srv *Server) handleListObjectsV2');b=s.index('// xmlAppendListKey',a)
q=s[a:b]
old='''	h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)
		if merr != nil {'''
new='''	h := &packHandles{fds: &srv.store.fds}
	var times []time.Time
	var firstErr error
	var firstErrAt = len(page.contents)
	if ma1669Parallel && len(page.contents)>=128 {
		select {
		case ma1669Extra<-struct{}{}:
			times=make([]time.Time,len(page.contents))
			cut:=len(times)/2
			var early,late error
			left,right:=cut,len(times)
			resolve:=func(from,to int, h *packHandles)(int,error){
				for i:=from;i<to;i++{
					t,e:=srv.store.manifestCreatedAt(page.contents[i].entry,h)
					if e!=nil{return i,e}
					times[i]=t
				}
				return to,nil
			}
			done:=make(chan struct{})
			go func(){
				defer close(done)
				defer func(){<-ma1669Extra}()
				h:=&packHandles{fds:&srv.store.fds}
				left,early=resolve(0,cut,h)
			}()
			right,late=resolve(cut,len(times),h)
			<-done
			if early!=nil{firstErrAt,firstErr=left,early}else if late!=nil{firstErrAt,firstErr=right,late}
		default:
		}
	}
	for i, obj := range page.contents {
		var createdAt time.Time
		var merr error
		if times==nil {createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)} else if i==firstErrAt{merr=firstErr}else{createdAt=times[i]}
		if merr != nil {'''
assert q.count(old)==1
s=s[:a]+'''var ma1669Parallel bool
var ma1669Extra=make(chan struct{},1)

'''+q.replace(old,new)+s[b:]
p.write_text(s)
