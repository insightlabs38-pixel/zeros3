from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
i=s.index('// resolveDirSyncCommit settles')
s=s[:i]+'''// An absent key observed before and after an ambiguous commit does
// not establish whether the first publication ever took effect.
var errSyncAbsentCommitUnresolved = errors.New("sync: create outcome unknown; destination absent after missing commit reply")

'''+s[i:]
once('canReplay := req.ExpectAbsent || req.ExpectedPublication != 0','canReplay := !req.ExpectAbsent && req.ExpectedPublication != 0')
i=s.index('func resolveDirSyncCommit(')
s=s[:i]+s[i:].replace('if desc, err := nativeObjectDescription(items[0], obj); err == nil && desc.VersionID != \"\" &&', 'desc, describeErr := nativeObjectDescription(items[0], obj)\n\tif describeErr == nil && desc.VersionID != \"\" &&',1)
q=s.index('\n\tif !canReplay {',i)
s=s[:q]+'''
	if req.ExpectAbsent {
		if items[0].Status == http.StatusNotFound {
			return errSyncAbsentCommitUnresolved
		}
		if describeErr != nil || desc.VersionID == "" {
			return fmt.Errorf("sync: create outcome unknown; describe status %d", items[0].Status)
		}
		return fmt.Errorf("sync: %w", errSyncRemoteConflict)
	}
'''+s[q:]
Path(sys.argv[2]).write_text(s)
