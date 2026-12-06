#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
lib=Path(sys.argv[2]).read_text()
a=lib.index('type location100')
b=lib.index('func manifestTimes100',a)
helper=lib[a:b]+'''func groupedManifestTimes100(s *Store,rows []listedObject)([]time.Time,error){
 times:=make([]time.Time,len(rows))
 errs:=make([]error,len(rows))
 var h packHandles
 defer h.close()
 for _,x:=range manifestOrder100(s,rows){times[x.i],errs[x.i]=s.manifestCreatedAt(rows[x.i].entry,&h)}
 for _,err:=range errs{if err!=nil{return nil,err}}
 return times,nil
}

'''+lib[lib.index('// A prefix sample'):]
i='func (srv *Server) handleListObjectsV2('
assert s.count(i)==1
s=s.replace(i,helper+'\n'+i,1)
a='''	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
b='''	var grouped []time.Time
	if wantGrouped100(srv.store,page.contents){
		var err error
		grouped,err=groupedManifestTimes100(srv.store,page.contents)
		if err!=nil{writeS3Error(w,"InternalError",err.Error(),"/"+bucket);return}
	}
	for i, obj := range page.contents {
		var createdAt time.Time
		var merr error
		if grouped!=nil {createdAt=grouped[i]} else {createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)}'''
assert s.count(a)==1
sys.stdout.write(s.replace(a,b,1))
