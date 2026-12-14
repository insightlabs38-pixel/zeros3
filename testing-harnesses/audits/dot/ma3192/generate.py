from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3188/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
sub('''var ma3188Enabled atomic.Bool
var ma3188Reused,ma3188PageChecks atomic.Int64''','''// Bound the additional proof list, and avoid allocating session proof state
// for small trees or legacy snapshots. This does not relax the token budget.
const minSnapshotSessionShareRows = 1024
const maxSnapshotSessionProofPages = 4096''')
sub('''    ma3188Reused.Add(1)
    ma3188PageChecks.Add(int64(len(ix.proof.pages)))
''','')
sub('''    var ix *snapshotIndex
    reuse:=ma3188Enabled.Load()
    if reuse{
        ix=t.copyLiveSession(id)
        if ix!=nil&&!s.reproveSessionIndex(id,ix){ix=nil}
    }''','''    ix:=t.copyLiveSession(id)
    if ix!=nil&&!s.reproveSessionIndex(id,ix){ix=nil}''')
sub('''        var d snapshotDescriptorV1
        var fi os.FileInfo
        var proof *snapshotMemo
        var err error
        if reuse{d,_,fi,err=s.readSnapshotFrameStatProof(id,&proof)}else{d,fi,err=s.readSnapshotStat(id)}''','''        var proof *snapshotMemo
        d,_,fi,err:=s.readSnapshotFrameStatProof(id,&proof)''')
sub('''    missing:=s.snapMemoGet(id)==nil
    if missing||proof!=nil{
        frame:=sha256.Sum256(data)
        if missing{s.snapMemoPut(id,&snapshotMemo{frame:frame,pages:pages,fp:graphSnapPrint(&d),summary:summarizeSnapshot(d)})}
        if proof!=nil{*proof=&snapshotMemo{frame:frame,pages:pages}}
    }''','''    missing:=s.snapMemoGet(id)==nil
    share:=proof!=nil&&paged&&len(d.Entries)>=minSnapshotSessionShareRows&&len(pages)>0&&len(pages)<=maxSnapshotSessionProofPages
    if missing||share{
        frame:=sha256.Sum256(data)
        if missing{s.snapMemoPut(id,&snapshotMemo{frame:frame,pages:pages,fp:graphSnapPrint(&d),summary:summarizeSnapshot(d)})}
        if share{*proof=&snapshotMemo{frame:frame,pages:pages}}
    }''')
sub('''// N times. It is not a store-wide memo: an index exists only while the
// session that asked for it is open, is never shared between sessions, and is
// dropped when the restore closes it, when it sits idle, when the snapshot is''','''// N times. Large paged indexes can share immutable arrays only with another
// live token after rereading and proving its entire snapshot. It is not a
// store-wide cache. Each lease is dropped on close, idle expiry, when the snapshot is''')
assert 'ma3188' not in s
b.write_text(s)
