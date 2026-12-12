from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('func (s *Store) planBundleSnapshot(id')
end=s.index('// exportBundleFile writes',start)
v=s[start:end]
v=v.replace('planBundleSnapshot(id string)','ma1963Plan(id string,mode int)').replace('s.planBundleSnapshotFrame(d, frame)','s.ma1963Frame(d,frame,mode)')
v=v.replace('planBundleSnapshotFrame(d snapshotDescriptorV1, frame []byte)','ma1963Frame(d snapshotDescriptorV1,frame []byte,mode int)')
v=v.replace('_, m, err := s.readBundleManifest(r)','_,m,err:=s.ma1963Manifest(r,mode)')
v=v.replace('writeBundleManifestRecords(w io.Writer, refs []bundleManifestRef)','ma1963Write(w io.Writer, refs []bundleManifestRef,mode int)')
v=v.replace('data, _, err := s.readBundleManifest(r)','''var data []byte
  var err error
  if mode&2!=0{
   data,err=s.ma1963Bytes(r)
   if err==nil&&sha256.Sum256(data)!=r.sha{err=bundleErr("manifest %s does not match its recorded sha256",r.uuid)}
  }else{data,_,err=s.ma1963Manifest(r,mode)}''')
v=v.replace('exportBundle(id string, w io.Writer, compress bool)','ma1963Export(id string,w io.Writer,compress bool,mode int)')
v=v.replace('s.planBundleSnapshot(id)','s.ma1963Plan(id,mode)').replace('s.writeBundleManifestRecords(hw, refs)','s.ma1963Write(hw,refs,mode)')
helper='''
func(s *Store) ma1963Bytes(r bundleManifestRef)([]byte,error){
 b,err:=s.loadManifestBytes(r.uuid,r.sha)
 if err!=nil{return nil,manifestUnavailable(err)}
 if len(b)>maxBundleManifest{return nil,bundleErr("manifest %s of %d bytes is too large for a bundle",r.uuid,len(b))}
 return b,nil
}
func(s *Store) ma1963Manifest(r bundleManifestRef,mode int)([]byte,manifestV1,error){
 if mode&1==0{return s.readBundleManifest(r)}
 data,err:=s.ma1963Bytes(r)
 if err!=nil{return nil,manifestV1{},err}
 m,err:=parseBundleManifest(r.uuid,data,r.sha)
 if err!=nil{return nil,m,err}
 return data,m,nil
}

'''
s=s[:end]+helper+v+s[end:]
start=s.index('func (s *Store) exportDeltaMode(')
end=s.index('\n}',start)+2
v=s[start:end].replace('exportDeltaMode(baseID, targetID string, w io.Writer, compress, changesOnly bool)','ma1963Delta(baseID,targetID string,w io.Writer,compress,changesOnly bool,mode int)')
assert v.count('s.planBundleSnapshot(')==2 and v.count('s.writeBundleManifestRecords(hw, refs)')==1
v=v.replace('s.planBundleSnapshot(targetID)','s.ma1963Plan(targetID,mode)').replace('s.planBundleSnapshot(baseID)','s.ma1963Plan(baseID,mode)').replace('s.writeBundleManifestRecords(hw, refs)','s.ma1963Write(hw,refs,mode)')
p.write_text(s[:end]+'\n\n'+v+s[end:])
