#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('	var batch []timeResult100',s.index('func (srv *Server) handleListObjectsV2('))
b=s.index('	for i, obj := range page.contents',a)
s=s[:a]+'''	var batch []timeResult100
	if mode:=int(mode100.Load());mode!=0&&len(page.contents)>=64{
		var err error
		switch mode{
		case 1:
			if wantGrouped100(srv.store,page.contents){batch,err=manifestTimes100(srv.store,page.contents,2)}
		case 2:batch,err=windowTimes163(srv.store,page.contents,64,false)
		case 3:batch,err=windowTimes163(srv.store,page.contents,128,false)
		case 4:batch,err=windowTimes163(srv.store,page.contents,256,false)
		case 5:batch,err=windowTimes163(srv.store,page.contents,128,true)
		case 6:batch,err=windowTimes163(srv.store,page.contents,256,true)
		}
		if err!=nil{writeS3Error(w,"InternalError",err.Error(),"/"+bucket);return}
	}
'''+s[b:]
sys.stdout.write(s)
