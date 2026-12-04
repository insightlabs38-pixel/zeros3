#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
start=a.index('type bundleImporter struct {');stop=a.index('func (s *Store) newBundleImporter',start)
x=a[start:stop]
old='staged             []stagedManifest'
assert x.count(old)==1
x=x.replace(old,old+'\n manifestScratch []byte')
a=a[:start]+x+a[stop:]
f=a.index('func (im *bundleImporter) manifest(')
insert="""// Reimport identity is byte identity, not another digest of the already
// verified wire bytes. Still read the existing file to EOF and return an
// operating-system read error before diagnosing the content.
func (im *bundleImporter) sameManifest(path string, want []byte) (bool,error) {
 f,err:=os.Open(path)
 if err!=nil{return false,err}
 defer f.Close()
 if im.manifestScratch==nil{im.manifestScratch=make([]byte,32<<10)}
 left:=want
 equal:=true
 for {
  n,rerr:=f.Read(im.manifestScratch)
  if n!=0 && equal {
   if n>len(left)||!bytes.Equal(left[:n],im.manifestScratch[:n]){equal=false}else{left=left[n:]}
  }
  if rerr==io.EOF{return equal&&len(left)==0,nil}
  if rerr!=nil{return false,rerr}
 }
}

"""
a=a[:f]+insert+a[f:]
lo=a.index('func (im *bundleImporter) manifest(');hi=a.index('func (im *bundleImporter) chunk(',lo)
s=a[lo:hi]
before='existing, rerr := os.ReadFile(path)'
assert s.count(before)==1;s=s.replace(before,'same, rerr := im.sameManifest(path, data)')
s=s.replace('if sha256.Sum256(existing) != sha256.Sum256(data) {','if !same {').replace('if !bytes.Equal(existing, data) {','if !same {')
assert s.count('if !same {')==1
a=a[:lo]+s+a[hi:]
Path(sys.argv[2]).write_text(a)
