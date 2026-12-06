#!/usr/bin/env python3
"""Extract MA177's exact catalog proof with a test-only readable page source."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func snapshotPagedSummary177(')
j=s.index('// readSnapshot looks up exactly',i)
f=s[i:j].replace('func snapshotPagedSummary177(s *Store, raw []byte, c *snapshotPageCache177)', 'func lr117Summary(s *Store, raw []byte, c *snapshotPageCache177, fetch func([32]byte,bool)([]byte,error))')
a=f.index('dir := filepath.Join(s.root, snapshotPagesDir)')
b=f.index('\n',a)
f=f[:a]+f[b:]
a=f.index('path := filepath.Join(dir, hex.EncodeToString(sha[:]))')
b=f.index('\n\t}, func',a)
f=f[:a]+'_,ok:=c.pages[sha];return fetch(sha,ok)'+f[b:]
print('package main\n\nimport ("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"errors";"fmt";"hash/crc32";"slices")\n\n'+f)
