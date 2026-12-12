from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) planBundleSnapshot(id')
b=s.index('// writeBundleManifestRecords',a)
v=s[a:b].replace('planBundleSnapshot(id string)','ma1973Plan(id string)',1).replace('s.planBundleSnapshotFrame(d, frame)','s.ma1973Frame(d,frame)',1).replace('planBundleSnapshotFrame(d snapshotDescriptorV1, frame []byte)','ma1973Frame(d snapshotDescriptorV1,frame []byte)',1)
old='''for _, r := range sp.refs {
		_, m, err := s.readBundleManifest(r)'''
assert v.count(old)==1
v=v.replace(old,'''var priorSHA string
 var prior []chunkRef
 for _,r:=range sp.refs{
  _,m,err:=s.readBundleManifest(r)''',1)
old='''if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
			return sp, err
		}'''
assert v.count(old)==1
v=v.replace(old,'''n:=int64(len(m.Chunks))
  if sp.occurrences>int64(maxBundleChunkOccurrences)-n{
   return sp,bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)
  }
  sp.occurrences+=n
  // Full parse and SHA validation already happened above. An
  // identical vector adds no new logical dependency or length.
  if len(prior)>=8 && m.ObjectSHA256==priorSHA && slices.Equal(prior,m.Chunks){continue}
  if len(m.Chunks)>=8{priorSHA,prior=m.ObjectSHA256,m.Chunks}else{priorSHA,prior="",nil}
  if sp.plan,err=appendManifestChunks(sp.plan,m);err!=nil{return sp,err}''',1)
v=v.replace('sp.occurrences = int64(len(sp.plan))','',1)
p.write_text(s[:b]+v+s[b:])
