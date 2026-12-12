from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2235/generate.py',str(p)],check=True)
s=p.read_text()
s=s.replace('var ma2235Mode atomic.Bool','var ma2237Mode atomic.Int32').replace('var ma2235Buffered atomic.Int64','var ma2237Buffered,ma2237PreparedPeak,ma2237Dropped,ma2237RetentionLimit atomic.Int64')
a=s.index('func (s *Store) offloadObject(');z=s.index('\nfunc ',a+6);q=s[a:z]
old='''var cachedID packIndexIdentity
 var cachedIndex []byte
 buffered:=ma2235Mode.Load() && len(g)==1 && size<=2<<20 && size<=remotePartBytes'''
assert q.count(old)==1
q=q.replace(old,'''var cachedID []packIndexIdentity
 var cachedIndex [][]byte
 mode:=ma2237Mode.Load()
 buffered:=mode!=0 && size<=remotePartBytes && (len(g)==1 && size<=2<<20 || mode>=2 && len(g)>1 && len(g)<=16 && size<=4<<20)
 remember:=buffered''')
old='''proof:=bytes.NewReader(data)
   var err error
   cachedID,err=readPackIndexIdentity(proof,size)
   if err!=nil{return err}
   cachedIndex,err=buildRemoteReadIndex(proof,size,g[0].info.id,0)
   if err!=nil{return err}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   fireTestHook(hookRemoteBeforeUpload)
   _,err=rs.put(ctx,key,"",data)
   return err'''
assert q.count(old)==1
q=q.replace(old,'''cachedID=make([]packIndexIdentity,len(g))
   cachedIndex=make([][]byte,len(g))
   total:=0
   lim:=int(ma2237RetentionLimit.Load())
   if lim==0{lim=256<<10}
   for i,m:=range members {
    proof:=bytes.NewReader(data[m.Offset:m.Offset+m.Size])
    id,err:=readPackIndexIdentity(proof,m.Size)
    if err!=nil{return err}
    ri,err:=buildRemoteReadIndex(proof,m.Size,m.ID,m.Offset)
    if err!=nil{return err}
    if !remember{continue}
    total+=cap(ri)
    if total>lim {
     remember=false
     cachedID,cachedIndex=nil,nil
     ma2237Dropped.Add(1)
     continue
    }
    cachedID[i],cachedIndex[i]=id,ri
   }
   if remember && int64(total)>ma2237PreparedPeak.Load(){ma2237PreparedPeak.Store(int64(total))}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   if len(g)>1{key="bundles/"+sum+remoteBundleSuffix}
   fireTestHook(hookRemoteBeforeUpload)
   _,err:=rs.put(ctx,key,"",data)
   return err''')
q=q.replace('ma2235Buffered.Add(1)','ma2237Buffered.Add(1)')
old='''id,ri:=cachedID,cachedIndex
  var err error
  if !buffered{'''
assert q.count(old)==1
q=q.replace(old,'''var id packIndexIdentity
  var ri []byte
  var err error
  if remember{id,ri=cachedID[i],cachedIndex[i]}else{''')
p.write_text(s[:a]+q+s[z:])
