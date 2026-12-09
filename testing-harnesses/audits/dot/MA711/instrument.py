from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
for old,new in [
 ("func (srv *Server) handleDeleteObject(w", "var ma711AfterFirst func(bool)\n\nfunc (srv *Server) handleDeleteObject(w"),
 ("err := srv.store.DeleteObject(bucket, key)\n", "err := srv.store.DeleteObject(bucket, key)\n if errors.Is(err,syscall.ENOSPC) && ma711AfterFirst!=nil {ma711AfterFirst(false)}\n"),
 ("if len(retry) > 0 && srv.store.", "if len(retry)>0 && ma711AfterFirst!=nil {ma711AfterFirst(true)}\n if len(retry) > 0 && srv.store.")
]:
    assert s.count(old)==1,old
    s=s.replace(old,new,1)
Path(sys.argv[2]).write_text(s)
