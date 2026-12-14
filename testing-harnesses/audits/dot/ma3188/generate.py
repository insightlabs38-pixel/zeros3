from pathlib import Path
import sys
owner,out=map(Path,sys.argv[1:])
s=owner.read_text()
def swap(a,b):
    global s
    if s.count(a)!=1:raise SystemExit(f"pinned marker changed {a[:100]}")
    s=s.replace(a,b)
swap('\tfile       os.FileInfo\n\tcost','\tfile       os.FileInfo\n\tproof      *snapshotMemo // same immutable file and page identities, not a saved verdict\n\tcost')
a=s.index('// open validates snapshot id in full')
helper='''var ma3188Enabled atomic.Bool
var ma3188Reused,ma3188PageChecks atomic.Int64

func (t *snapshotSessionTable) copyLiveSession(id string) *snapshotIndex {
    now:=time.Now()
    t.mu.Lock()
    defer t.mu.Unlock()
    for _,old:=range t.sessions{
        if old.id==id && old.proof!=nil && now.Sub(old.used)<=snapshotSessionIdle{
            copied:=*old
            return &copied
        }
    }
    return nil
}

func (s *Store) reproveSessionIndex(id string,ix *snapshotIndex) bool {
    s.snapshotMu.RLock()
    defer s.snapshotMu.RUnlock()
    path:=s.snapshotPath(id) // valid ID from a live old session
    fi,err:=os.Stat(path)
    if err!=nil||fi.Size()!=ix.file.Size()||!fi.ModTime().Equal(ix.file.ModTime())||!os.SameFile(fi,ix.file){return false}
    sum,_,err:=hashBoundedFile(path,maxSnapshotPayload+snapshotHeaderSize+4)
    if err!=nil||sum!=ix.proof.frame||!s.snapshotPagesIntact(ix.proof,nil,nil){return false}
    after,err:=os.Stat(path)
    if err!=nil||after.Size()!=fi.Size()||!after.ModTime().Equal(fi.ModTime())||!os.SameFile(after,fi){return false}
    ix.file=after
    ma3188Reused.Add(1)
    ma3188PageChecks.Add(int64(len(ix.proof.pages)))
    return true
}

'''
s=s[:a]+helper+s[a:]
swap('''	d, fi, err := s.readSnapshotStat(id)
	if err != nil {
		return "", nil, err
	}
	ix, err := newSnapshotIndex(id, d, fi)
	if err != nil {
		return "", nil, err
	}
	token := newUUIDv7()''','''    var ix *snapshotIndex
    reuse:=ma3188Enabled.Load()
    if reuse{
        ix=t.copyLiveSession(id)
        if ix!=nil&&!s.reproveSessionIndex(id,ix){ix=nil}
    }
    if ix==nil{
        var d snapshotDescriptorV1
        var fi os.FileInfo
        var proof *snapshotMemo
        var err error
        if reuse{d,_,fi,err=s.readSnapshotFrameStatProof(id,&proof)}else{d,fi,err=s.readSnapshotStat(id)}
        if err!=nil{return "",nil,err}
        ix,err=newSnapshotIndex(id,d,fi)
        if err!=nil{return "",nil,err}
        ix.proof=proof
    }
    token:=newUUIDv7()''')
old='func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte, os.FileInfo, error) {'
swap(old,old+'''
    return s.readSnapshotFrameStatProof(id,nil)
}
func (s *Store) readSnapshotFrameStatProof(id string,proof **snapshotMemo) (snapshotDescriptorV1, []byte, os.FileInfo, error) {''')
old='''	if s.snapMemoGet(id) == nil { // DF89: a full read also records what it proved, for later summary reads
		s.snapMemoPut(id, &snapshotMemo{frame: sha256.Sum256(data), pages: pages, fp: graphSnapPrint(&d), summary: summarizeSnapshot(d)})
	}
	fireTestHook(hookSnapshotDecoded)'''
new='''    missing:=s.snapMemoGet(id)==nil
    if missing||proof!=nil{
        frame:=sha256.Sum256(data)
        if missing{s.snapMemoPut(id,&snapshotMemo{frame:frame,pages:pages,fp:graphSnapPrint(&d),summary:summarizeSnapshot(d)})}
        if proof!=nil{*proof=&snapshotMemo{frame:frame,pages:pages}}
    }
    fireTestHook(hookSnapshotDecoded)'''
swap(old,new)
out.write_text(s)
