#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
sub('func (srv *Server) handleListObjectsV2(', '''var mode100 atomic.Int32
var packOpens100 atomic.Int64
var countOpens100 = os.Getenv("LR100_OPEN_COUNT") != "off"
func (srv *Server) handleListObjectsV2(''')
sub('func openPackMode(path string, cached bool) (*packFile, error) {','''func openPackMode(path string, cached bool) (*packFile, error) {
	if countOpens100 {packOpens100.Add(1)}''')
sub('''	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)''','''	var batch []timeResult100
	if mode := int(mode100.Load()); mode != 0 && len(page.contents) >= 16 {
		if mode==5 {
			if wantGrouped100(srv.store,page.contents) {mode=2} else {mode=0}
		}
		if mode!=0 {
			var err error
			batch,err=manifestTimes100(srv.store,page.contents,mode)
			if err!=nil {writeS3Error(w,"InternalError",err.Error(),"/"+bucket);return}
		}
	}
	for i, obj := range page.contents {
		var createdAt time.Time
		var merr error
		if batch!=nil {createdAt=batch[i].stamp} else {createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)}''')
sys.stdout.write(s)
