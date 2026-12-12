from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2236/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) offloadObject(');z=s.index('\nfunc ',a+6);q=s[a:z]
x=q.index('var preparedID packIndexIdentity');y=q.index('\n\t\tif err!=nil{return size,0,0,err}',x) if '\n\t\tif err!=nil{return size,0,0,err}' in q[x:] else -1
# The previous generator has not run gofmt yet; match the full closure.
old='''var preparedID packIndexIdentity
 var preparedIndex []byte
 buffered := remoteCanBufferSingleton(len(g),size,remotePartBytes)
 if buffered {
  // An ordinary small PUT buffers this pack anyway. Verify the exact same
  // bytes and prepare their read index before PUT. Do not keep the upload
  // buffer alive for the independent remote verification that follows.
  err:=func() error{
   data:=make([]byte,int(size))
   if _,e:=io.ReadFull(readers[0],data);e!=nil{return e}
   proof:=bytes.NewReader(data)
   var e error
   preparedID,e=readPackIndexIdentity(proof,size)
   if e!=nil{return e}
   preparedIndex,e=buildRemoteReadIndex(proof,size,g[0].info.id,0)
   if e!=nil{return e}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   fireTestHook(hookRemoteBeforeUpload)
   _,e=rs.put(ctx,key,"",data)
   return e
  }()
  if err!=nil{return size,0,0,err}
 }else{'''
assert q.count(old)==1
q=q.replace(old,'''var prepared []remotePreparedPackProof
 if remoteCanBufferGroup(len(g),size,remotePartBytes) {
  // As with the ordinary single-PUT path, keep the upload buffer only
  // through PUT. Independent remote readback still follows.
  err:=func()error{
   data:=make([]byte,int(size))
   if _,e:=io.ReadFull(io.MultiReader(readers...),data);e!=nil{return e}
   var e error
   prepared,e=remotePreparePackProofs(data,members,remoteBundleProofMemory)
   if e!=nil{return e}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   if len(g)>1 {key="bundles/"+sum+remoteBundleSuffix}
   fireTestHook(hookRemoteBeforeUpload)
   _,e=rs.put(ctx,key,"",data)
   return e
  }()
  if err!=nil{return size,0,0,err}
 }else{''')
old='''id,ri:=preparedID,preparedIndex
  var err error
  if !buffered{'''
assert q.count(old)==1
q=q.replace(old,'''var id packIndexIdentity
  var ri []byte
  var err error
  if prepared!=nil{id,ri=prepared[i].id,prepared[i].index}else{''')
m=s.rfind('// offloadObject uploads',0,a);assert m>0
helper='''const (
 remoteSmallBundleProofMax=4<<20
 remoteSmallBundleMembers=16
 remoteBundleProofMemory=256<<10
)

func remoteCanBufferGroup(members int,size,partBytes int64) bool {
 if members==1{return remoteCanBufferSingleton(members,size,partBytes)}
 return members>1&&members<=remoteSmallBundleMembers&&size>0&&size<=remoteSmallBundleProofMax&&size<=partBytes
}

type remotePreparedPackProof struct{
 id packIndexIdentity
 index []byte
}

// remotePreparePackProofs proves each sealed pack from the same immutable
// bytes that will be sent. Hitting the retained-memory cap does not skip a
// proof: after PUT and independent readback the caller rebuilds the indexes
// through the ordinary publication path.
func remotePreparePackProofs(data []byte,members []remoteBundleMember,budget int)([]remotePreparedPackProof,error){
 out:=make([]remotePreparedPackProof,len(members))
 used:=0
 for i,m:=range members{
  if m.Offset<0||m.Size<0||m.Offset>int64(len(data))||m.Size>int64(len(data))-m.Offset{
   return nil,errors.New("remote: buffered member outside uploaded object")
  }
  view:=bytes.NewReader(data[m.Offset:m.Offset+m.Size])
  id,err:=readPackIndexIdentity(view,m.Size)
  if err!=nil{return nil,err}
  ri,err:=buildRemoteReadIndex(view,m.Size,m.ID,m.Offset)
  if err!=nil{return nil,err}
  if out==nil{continue}
  used+=cap(ri)
  if used>budget{out=nil;continue}
  out[i]=remotePreparedPackProof{id,ri}
 }
 return out,nil
}

'''
p.write_text(s[:m]+helper+s[m:a]+q+s[z:])
