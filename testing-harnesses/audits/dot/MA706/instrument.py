from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="func (srv *Server) handleDeleteObject(w http.ResponseWriter, bucket, key string) {\n\terr := srv.store.DeleteObject(bucket, key)"
assert s.count(a)==1
s=s.replace(a,"var ma706FailedDelete func()\n\n"+a+"\n\tif errors.Is(err, syscall.ENOSPC) && ma706FailedDelete != nil {ma706FailedDelete()}")
Path(sys.argv[2]).write_text(s)
