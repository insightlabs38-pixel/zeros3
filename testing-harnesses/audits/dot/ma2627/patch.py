from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime())','!sameSyncLocalFile(before, after)')
once('now.Size() != job.before.Size() || !now.ModTime().Equal(job.before.ModTime())','!sameSyncLocalFile(job.before, now)')
once('after.Size() != job.before.Size() || !after.ModTime().Equal(job.before.ModTime())','!sameSyncLocalFile(job.before, after)')
i=s.index('// finishScannedSyncFile completes')
s=s[:i]+'''// sameSyncLocalFile supplements the exact size/time check with an
// identity check, so a replacement at the same path that carries
// the same timestamp is not mistaken for the original file.
func sameSyncLocalFile(before, after os.FileInfo) bool {
	return os.SameFile(before, after) && before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

'''+s[i:]
Path(sys.argv[2]).write_text(s)
