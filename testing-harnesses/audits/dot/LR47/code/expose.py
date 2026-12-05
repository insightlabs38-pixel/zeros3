#!/usr/bin/env python3
"""Create an explicitly out-of-tree experiment hook after native planning."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="type ncNumcoreEncOpts struct {"
if s.count(a)!=1: raise RuntimeError("unexpected opts block")
s=s.replace(a,a+"""
	// LR47 test-only native plan probe; not part of the selected engine.
	lr47Override func(e *ncNumcore_encoder, ti int, t *ncNumcoreTensor, pl *ncNumcore_tplan) (*ncNumcore_tplan, error)
""",1)
b="\t\t\ttd := &obj.T[ti]"
at=s.index(b,s.index("func ncNumcoreEncode("))
s=s[:at]+"""
			if o.lr47Override != nil {
				pl,err=o.lr47Override(e,ti,t,pl)
				if err!=nil {
					dispErr=err
					cancel()
					return
				}
			}
"""+s[at:]
Path(sys.argv[2]).write_text(s)
