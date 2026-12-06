#!/usr/bin/env python3
"""Build a private experimental clone of the current ordered recall routine."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
start=s.index('func (s *Store) remoteRecall(')
end=s.index('// RemoteCollectReport',start)
q=s[start:end]
assert q.count('_, err = io.Copy(out, in)')==1
assert q.count('var verifyWS packVerifyWorkspace151')==1
q=q.replace('remoteRecall(ids []string, apply bool)',
            'remoteRecallQuantum91(ids []string, apply bool, quantum int)')
q=q.replace('var verifyWS packVerifyWorkspace151',
            'var verifyWS packVerifyWorkspace151\n\tvar copyBuf []byte')
q=q.replace('_, err = io.Copy(out, in)', '''if quantum <= 0 || p.size <= 0 {
			_, err = io.Copy(out, in)
		} else {
			n := int(min(int64(quantum), p.size))
			if len(copyBuf) < n {
				copyBuf = make([]byte, n)
			}
			_, err = io.CopyBuffer(struct{ io.Writer }{out}, struct{ io.Reader }{in}, copyBuf[:n])
		}''')
dst.write_text('''package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

'''+q)
