#!/usr/bin/env python3
"""Keep the MA5024 exact prototype, add a conservative active-width guard."""
import hashlib
from pathlib import Path
p=Path("ma5024/generate.py")
raw=p.read_bytes()
assert hashlib.sha256(raw).hexdigest()=="6b2f61074a45e43451c6c4449aa92ee5888d46d416808848819191c7dbcf8bda"
s=raw.decode()
needle='\tif len(doomed) < 16 || len(st.packs) < 64 {'
replacement='''	wide := false
	if len(st.packs) >= 4096 && len(doomed) >= 32 {
		n := 0
		for _, u := range doomed {
			if pending[[2]string{u.Tier, u.ID}] != nil {
				n++
				if n >= 32 {
					wide = true
					break
				}
			}
		}
	}
	if !wide {'''
assert s.count(needle)==1
exec(compile(s.replace(needle,replacement),str(p),"exec"))
