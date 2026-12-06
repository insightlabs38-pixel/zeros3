#!/usr/bin/env python3
from pathlib import Path
import sys

src,dst,mem=Path(sys.argv[1]),Path(sys.argv[2]),int(sys.argv[3])
assert mem in (256,512)
s=src.read_text()
i=s.index("func (s *Store) remoteRecall(")
j=s.index("// RemoteCollectReport",i)
f=s[i:j]
assert f.count("var verifyWS packVerifyWorkspace151")==1
f=f.replace("var verifyWS packVerifyWorkspace151","var verifyWS packVerifyWorkspace151\n\tvar copyBuf []byte")
assert f.count("_, err = io.Copy(out, in)")==1
f=f.replace("_, err = io.Copy(out, in)",'''// These full-pack scans deliberately bypass the page cache.
			// The generic copy's 32 KiB buffer otherwise determines
			// the direct HTTP range size, even for long contiguous bodies.
			n := int(min(p.size, QUANTUM<<10))
			if n <= 0 {
				_, err = io.Copy(out, in)
			} else {
				if len(copyBuf) < n {
					copyBuf = make([]byte, n)
				}
				_, err = io.CopyBuffer(struct{ io.Writer }{out}, struct{ io.Reader }{in}, copyBuf[:n])
			}'''.replace("QUANTUM",str(mem)))
dst.write_text(s[:i]+f+s[j:])
