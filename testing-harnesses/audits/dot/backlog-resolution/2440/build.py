from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// runRemote is ')
f=r'''// remoteRepairSingleSidecar reconstructs only a missing sidecar for an
// exactly identified single-object cold stub. Caller holds the exclusive
// store lock; the store need not be open. Bodies are staged on disk.
func remoteRepairSingleSidecar(ctx context.Context, root, id string, apply bool) (remoteSidecar,error) {
 var side remoteSidecar
 if !isHexDigestSHA256(id) || id!=strings.ToLower(id) {
  return side,errors.New("remote repair-sidecar requires the exact lowercase pack digest")
 }
 pp:=filepath.Join(tierPackDir(root,tierCold),id+packFileSuffix)
 sp:=remoteSidecarPath(pp)
 if _,err:=os.Lstat(sp); !os.IsNotExist(err) {
  if err==nil {err=errors.New("remote sidecar already exists")}
  return side,err
 }
 fi,err:=os.Lstat(pp)
 if err!=nil{return side,err}
 if !fi.Mode().IsRegular(){return side,errors.New("remote repair requires a regular local stub")}
 f,err:=os.Open(pp)
 if err!=nil{return side,err}
 defer f.Close()
 opened,err:=f.Stat()
 if err!=nil{return side,err}
 if !os.SameFile(fi,opened){return side,errors.New("remote stub changed at open")}
 var sh [packHeaderSize]byte
 if _,err=f.ReadAt(sh[:],0);err!=nil{return side,err}
 hdr,err:=stubPackHeader(sh[:])
 if err!=nil{return side,err}
 local,err:=readPackIndexIdentity(stubHeaderReader{r:f,hdr:hdr},fi.Size())
 if err!=nil{return side,err}
 if fmt.Sprintf("%x",local.bodySHA)!=id{return side,errors.New("remote stub identity differs from requested pack")}
 rs,err:=remoteStoreFor(root)
 if err!=nil{return side,err}
 fence:=func()error{
  m,e:=remoteRoleCheck(root,"repair-sidecar",false)
  if e!=nil{return e}
  if m==nil{return rs.refuseManaged(ctx)}
  // Do not resolve a pending registry transaction as a side effect of
  // a dry run (or this unrelated repair).
  if m.PendingGeneration!=0{return errors.New("resolve pending remote registry generation before sidecar repair")}
  _,_,e=ownerRegistry(ctx,root,rs,m)
  return e
 }
 if err=fence();err!=nil{return side,err}
 key:="packs/"+id+packFileSuffix
 size,err:=rs.head(ctx,key)
 if err!=nil{return side,err}
 if size!=fi.Size(){return side,errors.New("remote single object size differs from local stub")}
 work,err:=os.MkdirTemp(tierTmpDir(root,tierCold),"sidecar-repair-")
 if err!=nil{return side,err}
 defer os.RemoveAll(work)
 full:=filepath.Join(work,id+packFileSuffix)
 rf,err:=os.OpenFile(full,os.O_CREATE|os.O_EXCL|os.O_RDWR,0600)
 if err!=nil{return side,err}
 defer rf.Close()
 if err=rs.stream(ctx,key,size,func()io.Writer{
  if e:=rf.Truncate(0);e!=nil{return remoteRepairErrorWriter{e}}
  if _,e:=rf.Seek(0,io.SeekStart);e!=nil{return remoteRepairErrorWriter{e}}
  return rf
 });err!=nil{return side,err}
 if stat,e:=rf.Stat();e!=nil{return side,e}else if stat.Size()!=size{return side,errors.New("remote staged size mismatch")}
 inf,entries,err:=verifyPackFile(full)
 if err!=nil{return side,err}
 if inf.id!=id || inf.size!=size{return side,errors.New("remote single object identity mismatch")}
 got,err:=readPackIndexIdentity(rf,size)
 if err!=nil{return side,err}
 if got!=local{return side,errors.New("remote single object index differs from local stub")}
 h:=sha256.New()
 if _,err=io.Copy(h,io.NewSectionReader(rf,0,size));err!=nil{return side,err}
 side=remoteSidecar{Version:remoteSidecarVersion,ID:id,Key:key,Size:size,IndexOffset:int64(got.offset),ObjectSize:size,ObjectSHA256:hex.EncodeToString(h.Sum(nil))}
 ri,err:=buildRemoteReadIndex(rf,id,entries,0)
 if err!=nil{return side,err}
 if int64(len(ri))>side.IndexOffset-packHeaderSize{ri=nil}
 // A legacy (no embedded read index) stub is supported only when its
 // actual bytes prove that representation. Never regenerate the stub.
 matches:=false
 for _,index:=range [][]byte{ri,nil}{
  side.ReadIndexBytes=int64(len(index))
  side.ReadIndexSHA256=""
  if len(index)>0{sum:=sha256.Sum256(index);side.ReadIndexSHA256=hex.EncodeToString(sum[:])}
  if err=side.validate();err!=nil{return side,err}
  staged,e:=writeRemoteStub(work,rf,side,index)
  if e!=nil{return side,e}
  sf,e:=os.Open(staged)
  if e!=nil{return side,e}
  // Compare every byte, including sparse holes, with bounded scratch.
  equal,e:=remoteRepairEqualStub(f,sf,size)
  sf.Close()
  if e!=nil{return side,e}
  if equal{
   if e=checkRemoteStub(staged,&remoteBody{root:root,side:side},got,nil);e!=nil{return side,e}
   matches=true
   break
  }
  if len(index)==0{break}
 }
 if !matches{return side,errors.New("local stub bytes differ from verified remote representation")}
 if !apply{return side,nil}
 if err=fence();err!=nil{return side,err}
 now,err:=os.Lstat(pp)
 if err!=nil{return side,err}
 if !os.SameFile(fi,now)||now.Size()!=fi.Size()||!now.ModTime().Equal(fi.ModTime()){return side,errors.New("local stub changed during repair")}
 data,err:=json.Marshal(side)
 if err!=nil{return side,err}
 out,err:=os.CreateTemp(filepath.Dir(sp),".sidecar-repair-")
 if err!=nil{return side,err}
 defer os.Remove(out.Name())
 if _,err=out.Write(data);err!=nil{out.Close();return side,err}
 if err=out.Sync();err!=nil{out.Close();return side,err}
 if err=out.Close();err!=nil{return side,err}
 // Hard link is a same-directory atomic no-replace publication. Existing
 // sidecars are never overwritten, even if one appeared during proof.
 if err=os.Link(out.Name(),sp);err!=nil{return side,err}
 if err=syncDir(filepath.Dir(sp));err!=nil{return side,err}
 return side,nil
}

type remoteRepairErrorWriter struct{err error}
func(w remoteRepairErrorWriter)Write([]byte)(int,error){return 0,w.err}

func remoteRepairEqualStub(a,b io.ReaderAt,size int64)(bool,error){
 x,y:=make([]byte,1<<20),make([]byte,1<<20)
 for at:=int64(0);at<size;{
  n:=min(size-at,int64(len(x)))
  if _,err:=a.ReadAt(x[:n],at);err!=nil{return false,err}
  if _,err:=b.ReadAt(y[:n],at);err!=nil{return false,err}
  if !bytes.Equal(x[:n],y[:n]){return false,nil}
  at+=n
 }
 return true,nil
}

'''
s=s[:a]+f+s[a:]
a=s.index('func runRemote(args []string)')
b=s.index('// =============================================================================',a)
f=s[a:b]
q='"       zeros3 remote recall -store DIR [-pack ID ...] [-apply] [-json]\\n" +'
assert f.count(q)==1
f=f.replace(q,q+'\n\t\t"       zeros3 remote repair-sidecar -store DIR -pack ID [-apply] [-json]\\n" +',1)
q='"init", "offload", "recall", "collect", "status", "inventory", "manage", "backup"'
assert f.count(q)==1
f=f.replace(q,q+', "repair-sidecar"',1)
q='\tdefer lock.release()\n\ts, err := OpenStore(*storeDir)'
assert f.count(q)==1
f=f.replace(q,'''\tdefer lock.release()
 if cmd=="repair-sidecar" {
  if len(ids)!=1 || fs.NArg()!=0{fail(errors.New("repair-sidecar requires exactly one -pack digest"))}
  side,e:=remoteRepairSingleSidecar(context.Background(),*storeDir,ids[0],*apply)
  if e!=nil{fail(e)}
  emit(struct{DryRun bool `json:"dry_run"`; Sidecar remoteSidecar `json:"sidecar"`}{!*apply,side})
  return
 }
\ts, err := OpenStore(*storeDir)''',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
