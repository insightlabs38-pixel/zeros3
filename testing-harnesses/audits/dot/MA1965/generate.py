from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// readBundleManifest reads one manifest')
b=s.index('// bundleSnapshotPlan',a)
body='''// readBundleManifestData fetches exactly the manifest bytes named
// by the snapshot. A caller must still authenticate these bytes.
func (s *Store) readBundleManifestData(r bundleManifestRef)([]byte,error){
 data,err:=s.loadManifestBytes(r.uuid,r.sha)
 if err!=nil{return nil,manifestUnavailable(err)}
 if len(data)>maxBundleManifest{return nil,bundleErr("manifest %s of %d bytes is too large for a bundle",r.uuid,len(data))}
 return data,nil
}

// readBundleManifest uses one decode after the snapshot digest is
// checked. All the schema and chunk invariants are verified here.
func (s *Store) readBundleManifest(r bundleManifestRef)([]byte,manifestV1,error){
 data,err:=s.readBundleManifestData(r)
 if err!=nil{return nil,manifestV1{},err}
 m,err:=parseBundleManifest(r.uuid,data,r.sha)
 if err!=nil{return nil,m,err}
 return data,m,nil
}

'''
s=s[:a]+body+s[b:]
a=s.index('// writeBundleManifestRecords writes')
b=s.index('// exportBundle streams',a)
v=s[a:b]
v=v.replace('''// writeBundleManifestRecords writes refs' manifest records (UUID order),
// re-reading and re-validating each manifest. Full and delta bundles share
// this identical section.''','''// writeBundleManifestRecords writes already-planned manifest records in UUID
// order. A fresh read must still match the planned digest, which binds the
// exact bytes whose syntax and chunk references the plan verified.''',1)
old='data, _, err := s.readBundleManifest(r)'
assert v.count(old)==1
v=v.replace(old,'data,err:=s.readBundleManifestData(r)',1)
old='rec := make([]byte, bundleManifestHdr)'
assert v.count(old)==1
v=v.replace(old,'''if sha256.Sum256(data)!=r.sha{
   return bundleErr("manifest %s does not match its recorded sha256",r.uuid)
  }
  '''+old,1)
s=s[:a]+v+s[b:]
p.write_text(s)
