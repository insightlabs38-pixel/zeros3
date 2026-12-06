#!/usr/bin/env python3
"""Wire authorized base-reference scratch into the exact existing read."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
edit('''func (s *Store) casReadOrVirtual(sum [32]byte) (data []byte, virtual bool, err error) {
	data, err = s.casRead(sum)''','''func (s *Store) casReadOrVirtual(sum [32]byte) (data []byte, virtual bool, err error) {
 return s.casReadOrVirtualH172(sum,nil)
}

func (s *Store) casReadOrVirtualH172(sum [32]byte,h *packHandles) (data []byte, virtual bool, err error) {
 data,err=s.casReadH(sum,nil,h)''')
edit('''func (s *Store) checkBaseRef(sum [32]byte, length uint32) error {
	data, _, err := s.casReadOrVirtual(sum)''','''func (s *Store) checkBaseRef(sum [32]byte, length uint32) error {
 return s.checkBaseRefH172(sum,length,nil)
}

// The operation-scoped handle may return private scratch. Do not retain data
// across callbacks; we only need the length of the same fully verified bytes.
func (s *Store) checkBaseRefH172(sum [32]byte,length uint32,h *packHandles)error{
 if h!=nil{h.expected103=int64(length)}
 data,_,err:=s.casReadOrVirtualH172(sum,h)''')
edit('''return readDeltaBundleWithBase(f, store.resolveDeltaBase, deltaSink{baseRef: store.checkBaseRef, baseManifest: store.readBundleManifest})''','''var scratch packDataScratch165
 scratch.limit=cdcMaxChunkSize
 handles:=packHandles{data165:&scratch}
 defer handles.close()
 return readDeltaBundleWithBase(f, store.resolveDeltaBase, deltaSink{
  baseRef:func(sum [32]byte,n uint32)error{return store.checkBaseRefH172(sum,n,&handles)},
  baseManifest:store.readBundleManifest,
 })''')
i=s.index('func (s *Store) importDeltaBundle(')
j=s.index('\nfunc bundleKind',i)
f=s[i:j]
a='''im := s.newBundleImporter()
	defer im.close()'''
b=a+'''
 var scratch packDataScratch165
 scratch.limit=cdcMaxChunkSize
 handles:=packHandles{data165:&scratch}
 defer handles.close()
'''
assert f.count(a)==1
f=f.replace(a,b,1)
a='s.checkBaseRef(sum, n)'
assert f.count(a)==1
f=f.replace(a,'s.checkBaseRefH172(sum,n,&handles)',1)
s=s[:i]+f+s[j:]
sys.stdout.write(s)
