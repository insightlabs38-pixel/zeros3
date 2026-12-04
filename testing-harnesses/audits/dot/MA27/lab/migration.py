#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
lo=a.index('func (s *Store) copyLegacyRoots(')
hi=a.index('func runLegacyCopy(',lo)
f=a[lo:hi]; start=f.index('\n\t\th := sha256.New()'); stop=f.index('\n\t\tm.VerifiedIngest',start)
body=f[start:stop].replace('if _, err := dst.casWrite(body); err != nil {','if _, err := batch.add(sum, body); err != nil {')
new="""
		if err := s.copyLegacyChunks(dst, m); err != nil {
			return err
		}"""
g=f[:start]+new+f[stop:]
body='\n'.join(x[1:] if x.startswith('\t') else x for x in body.split('\n'))
g+='''
// Copy into the private destination by a bounded batch. The source still
// verifies every chunk and the complete object. The destination batch
// finishes before the caller publishes the manifest or namespace entry.
func (s *Store) copyLegacyChunks(dst *Store, m manifestV1) error {
 batch := dst.newCASBatch()
 defer batch.Abort()'''+body+'''
 return batch.Flush()
}

'''
a=a[:lo]+g+a[hi:]
Path(sys.argv[2]).write_text(a)
