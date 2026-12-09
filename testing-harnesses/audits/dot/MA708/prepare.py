from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub("type spaceGate struct {","type spaceGate struct {\n ballastReleaseMu sync.Mutex\n ballastReleases atomic.Uint64")
sub("func (s *Store) releaseBallast(why string) bool {","func (s *Store) releaseBallast(why string) bool {\n s.space.ballastReleaseMu.Lock()\n defer s.space.ballastReleaseMu.Unlock()")
sub('log.Printf("zeros3: released space ballast storage: %s", why)','s.space.ballastReleases.Add(1)\n log.Printf("zeros3: released space ballast storage: %s", why)')
sub("// relieveSpace releases",'''// retryDeleteAfterBallast succeeds for a local release in the lifetime of
// this attempt, even if another handler did the removal. No stale release
// from before the first attempt or from an unrelated process grants a retry.
func(s *Store) retryDeleteAfterBallast(before uint64) bool {
 if s.releaseBallast("a delete met a full filesystem") {return true}
 return s.space.ballastReleases.Load()!=before
}

// relieveSpace releases''')
sub("func (srv *Server) handleDeleteObject(w http.ResponseWriter, bucket, key string) {\n\terr :=","func (srv *Server) handleDeleteObject(w http.ResponseWriter, bucket, key string) {\n before:=srv.store.space.ballastReleases.Load()\n err :=")
sub("errors.Is(err, syscall.ENOSPC) && srv.store.releaseBallast(\"a delete met a full filesystem\")","errors.Is(err, syscall.ENOSPC) && srv.store.retryDeleteAfterBallast(before)")
sub("\tsrv.store.submitRootCommits(mutations)\n\tvar retry","\tbefore:=srv.store.space.ballastReleases.Load()\n srv.store.submitRootCommits(mutations)\n\tvar retry")
sub("len(retry) > 0 && srv.store.releaseBallast(\"a delete met a full filesystem\")","len(retry) > 0 && srv.store.retryDeleteAfterBallast(before)")
Path(sys.argv[2]).write_text(s)
