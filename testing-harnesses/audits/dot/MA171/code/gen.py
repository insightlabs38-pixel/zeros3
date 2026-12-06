#!/usr/bin/env python3
"""Generate independent single-parse / bounded inventory source ablations."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
lib=Path(sys.argv[2]).read_text()
mode=sys.argv[3]
assert mode in {"parse","fold","both","experiment"}
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)

if mode in {"parse","both","experiment"}:
 i=s.index('func parseBundleManifest(')
 j=s.index('func appendManifestChunks(',i)
 p=s[i:j]
 k=p.index('\tif m.ManifestFormatVersion')
 before,after=p[:k],p[k:]
 after=after.replace('return m, bundleErr(', 'return bundleErr(').replace('return m, nil','return nil')
 b=before+''' return m, validateBundleManifest171(uuid,m)
}

func validateBundleManifest171(uuid string, m manifestV1) error {
'''+after
 s=s[:i]+b+s[j:]
 a='''\tif _, err := parseBundleManifest(r.uuid, data, r.sha); err != nil {
		return nil, m, err
	}
	return data, m, nil
}'''
 b=''' if sha256.Sum256(data)!=r.sha {return nil,m,bundleErr("manifest %s does not match its recorded sha256",r.uuid)}
 if err:=validateBundleManifest171(r.uuid,m);err!=nil{return nil,m,err}
 return data,m,nil
}'''
 if mode=='experiment':
  b=''' if !testBundleParse171 {
  if _,err:=parseBundleManifest(r.uuid,data,r.sha);err!=nil{return nil,m,err}
  return data,m,nil
 }
'''+b
 edit(a,b)

if mode in {"fold","both","experiment"}:
 i=s.index('func (s *Store) planBundleSnapshotFrame(')
 j=s.index('// writeBundleManifestRecords',i)
 p=s[i:j]
 a=p.index('\tfor _, r := range sp.refs')
 b=p.index('\tfor _, c := range sp.plan',a)
 stock=p[a:b]
 folded=''' var inventory bundleInventory171
 for _,r:=range sp.refs{
  _,m,err:=s.readBundleManifest(r)
  if err!=nil{return sp,err}
  if err:=inventory.addManifest(m);err!=nil{return sp,err}
 }
 sp.occurrences=int64(inventory.occurrences)
 sp.plan,err=inventory.finish()
 if err!=nil{return sp,err}
'''
 if mode=='experiment':
  folded='if testBundleFold171 {\n'+folded+'}else{\n'+stock+'}\n'
 s=s[:i]+lib+'\n'+p[:a]+folded+p[b:]+s[j:]
if mode=='experiment':
 edit('func parseBundleManifest(','''var testBundleParse171, testBundleFold171 bool

func parseBundleManifest(''')
sys.stdout.write(s)
