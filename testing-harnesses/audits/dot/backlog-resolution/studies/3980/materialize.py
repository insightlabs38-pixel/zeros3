from pathlib import Path
import sys,difflib,subprocess
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
anchor='// TreeRestoreResult says where the content of a restored directory came from.'
assert old.count(anchor)==1
part=r'''
// FileTreeRollbackRestoreRequest is an explicit local-only capture-before-update
// workflow. Out must be an existing, quiescent directory disjoint from the
// store; this is not a filesystem snapshot of an actively changing directory.
type FileTreeRollbackRestoreRequest struct {
 Tree string
 Generation uint64
 Out string
 Delete,Owners bool
 Check func(stage string) error
}

// FileTreeRollbackRestoreResult retains the durable observed before-generation
// even if the subsequent staged restore fails. The before root's commitment
// identifies the exact captured representation, not a live-host snapshot time.
type FileTreeRollbackRestoreResult struct {
 Before *FileTreeRoot `json:"before,omitempty"`
 Capture FileTreeSyncResult `json:"capture"`
 Restore TreeRestoreResult `json:"restore"`
 // PublicationObserved means the native restore reached its post-exchange
 // receipt; a later durability/cleanup error can still occur. False on
 // error does not promise an unchanged host.
 PublicationObserved bool `json:"publication_observed"`
 Completed bool `json:"completed"`
}

// FileTreeRestoreWithRollback captures the existing host tree with checksums
// before restoring one pinned local generation. On a restore error the caller
// still receives the already durable rollback root. The caller must ensure
// exclusive control of the host directory; neither this nor ordinary restore
// serializes other applications' writes to that directory.
func (s *Store) FileTreeRestoreWithRollback(ctx context.Context, q FileTreeRollbackRestoreRequest)(res FileTreeRollbackRestoreResult,err error){
 if q.Tree==""||q.Out==""||s.sharedOpen||s.bundles!=nil{return res,fmt.Errorf("rollback restore needs a writable local store and explicit tree/output")}
 if err=ctx.Err();err!=nil{return res,err}
 out,err:=filepath.Abs(q.Out);if err!=nil{return res,err}
 fi,err:=os.Lstat(out);if err!=nil{return res,err};if !fi.IsDir(){return res,fmt.Errorf("rollback restore output must be an existing directory")}
 real,err:=filepath.EvalSymlinks(out);if err!=nil{return res,err}
 store,err:=filepath.Abs(s.root);if err!=nil{return res,err};store,err=filepath.EvalSymlinks(store);if err!=nil{return res,err}
 contains:=func(a,b string)bool{r,e:=filepath.Rel(a,b);return e==nil&&(r=="."||r!=".."&&!strings.HasPrefix(r,".."+string(filepath.Separator)))}
 if contains(real,store)||contains(store,real){return res,fmt.Errorf("rollback restore output overlaps store")}
 // A local configured tier can itself resolve through a symlink. Refuse
 // overlap with every present tier rather than only the store directory.
 for _,t:=range []tier{tierWarm,tierCold}{
  tr,e:=filepath.EvalSymlinks(tierRoot(store,t))
  if errors.Is(e,fs.ErrNotExist){continue};if e!=nil{return res,e}
  if contains(real,tr)||contains(tr,real){return res,fmt.Errorf("rollback restore output overlaps store tier")}
 }
 // Validate and pin the requested source before performing host recovery or capture.
 source,err:=s.FileTreeOpenReader(q.Tree,q.Generation);if err!=nil{return res,err};defer source.Close()
 if err=rsPutBack(out);err!=nil{return res,err}
 fi,err=os.Lstat(out);if err!=nil{return res,err};if !fi.IsDir(){return res,fmt.Errorf("rollback restore output changed")}
 // Refuse a path replacement between validation and capture.
 now,err:=filepath.EvalSymlinks(out);if err!=nil{return res,err}
 if now!=real{return res,fmt.Errorf("rollback restore output changed")}
 w,err:=s.fileTreeNew();if err!=nil{return res,err}
 res.Capture,err=w.SyncDir(real,"/",FileTreeSyncOptions{Checksum:true})
 if err==nil&&len(res.Capture.Changing)!=0{err=fmt.Errorf("rollback capture observed changing source")}
 if err==nil{err=ctx.Err()}
 if err==nil{res.Before,err=w.Commit()}
 err=errors.Join(err,w.Close())
 if err!=nil{return res,err}
 if err=ctx.Err();err!=nil{return res,err}
 src:=&treeStore{s:s};defer src.close()
 res.Restore,err=restoreTree(ctx,treeRestoreConfig{Source:src,Tree:source.root.Tree,Gen:source.root.Gen,Out:real,Update:true,Delete:q.Delete,Owners:q.Owners,Check:q.Check})
 res.PublicationObserved=res.Restore.Tree==source.root.Tree&&res.Restore.Generation==source.root.Gen&&res.Restore.Commitment==fmt.Sprintf("%x",source.root.commit)
 if err==nil&&!res.PublicationObserved{err=fmt.Errorf("rollback restore completed without publication receipt")}
 res.Completed=err==nil
 return res,err
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n'+part).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
new=old.replace(anchor,part+anchor)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
