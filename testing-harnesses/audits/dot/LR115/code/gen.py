#!/usr/bin/env python3
"""Local test-only variations of the native snapshot writer."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) buildSnapshotPages(')
j=s.index('func (s *Store) decodeStoredSnapshot(',i)
s=s[i:j]
s=s.replace('buildSnapshotPages(d snapshotDescriptorV1, legacy []byte)', 'lr115BuildPages(d snapshotDescriptorV1, payload []byte, legacy []byte, digest [32]byte, scratch *bytes.Buffer, counts *lr115PageCounts, lanes *lr115WriteLanes)')
s=s.replace('return legacy, nil','return lr115Fallback(payload,legacy), nil')
s=s.replace('prior, err := readBoundedFile(path, metaPageLimit)','''counts.visits++
  var prior []byte
  var err error
  if scratch != nil { prior,err=readSnapshotOwned113(path, metaPageLimit,scratch)
  } else { prior,err=readBoundedFile(path,metaPageLimit) }
 ''')
s=s.replace('if err == nil {\n\t\t\tif !bytes.Equal','if err == nil {\n counts.hits++; counts.readBytes+=len(prior)\n\t\t\tif !bytes.Equal')
s=s.replace('return writeFileDurable(filepath.Join(s.root, "tmp"), path, body)','counts.new++; counts.writeBytes+=len(body); return writeFileDurable(filepath.Join(s.root, "tmp"), path, body)')
s=s.replace('dir := filepath.Join(s.root, snapshotPagesDir)', 'dir := filepath.Join(s.root, snapshotPagesDir); if lanes!=nil && lanes.dir!=""{dir=lanes.dir}')
s=s.replace('return writeFileDurable(filepath.Join(s.root, "tmp"), path, body)', 'if lanes!=nil {return lanes.add(path,body)}; return writeFileDurable(filepath.Join(s.root, "tmp"), path, body)')
s=s.replace('if err := syncDir(dir);', 'if lanes!=nil {if err=lanes.flush();err!=nil{return nil,err}}; if err := syncDir(dir);')
s=s.replace('legacy: sha256.Sum256(legacy)', 'legacy: digest')
s=s.replace('func (s *Store) lr115BuildPages','func (s *Store) lr115BuildPages')
print('package main\nimport ("bytes";"crypto/sha256";"encoding/hex";"fmt";"os";"path/filepath";"strings";"unicode/utf8")\nvar _ = sha256.Size\n'+s)
