#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index('func (s *Store) classifyRebalancePack152(')
end=s.index('// designated',a)
f=s[a:end]
p='\tp := st.packs[idx]\n\tf, err := openPackScan(p.path)'
assert f.count(p)==1
f=f.replace(p,'''	p := st.packs[idx]
	if !opt.Compress || !nativeColdRecords || p.native != 0 {
		// No metadata sample can be requested on this path.
		c, err := s.classifyPack(st, idx, tg, loose)
		if err != nil {
			return packClass{}, "", 0, err
		}
		action, to := s.rebalanceAction(p, c, opt)
		return c, action, to, nil
	}
	f, err := openPackScan(p.path)''')
p='action == "move" && to == tierCold && opt.Compress && nativeColdRecords && p.native == 0 && probePackSample152(f, entries)'
assert f.count(p)==1
f=f.replace(p,'action == "move" && to == tierCold && probePackSample152(f, entries)')
dst.write_text(s[:a]+f+s[end:])
