#!/usr/bin/env python3
"""Use the first validated pack directory for one planner decision only."""
from pathlib import Path
import sys
src, dst=map(Path,sys.argv[1:])
s=src.read_text()
i=s.index("func packLooksCompressible(p packInfo)")
j=s.index("// deferred",i)
prior=s[i:j]
a=prior.index("\tbuf := make")
body=prior[a:]
assert body.endswith("}\n\n")
s=s[:i]+prior[:a]+'''	return probePackSample152(f, entries)
}

func probePackSample152(f io.ReaderAt, entries []packEntry) bool {
'''+body+s[j:]
i=s.index("func (s *Store) classifyPack(")
j=s.index("// designated",i)
f=s[i:j]
a=f.index("\tc := packClass")
assert f.count("return c, nil")==1
rest=f[a:].replace("return c, nil","return c")
s=s[:i]+f[:a]+'''	return s.classifyPackEntries152(st, idx, tg, loose, entries), nil
}

func (s *Store) classifyPackEntries152(st *packState, idx int32, tg *tierTargets, loose map[[32]byte]int64, entries []packEntry) packClass {
	p := st.packs[idx]
'''+rest+'''// classifyRebalancePack152 shares a single opened, validated pack
// directory between classification and conditional sampling. No sample
// escapes this decision; the apply pass independently reclassifies.
func (s *Store) classifyRebalancePack152(st *packState, idx int32, tg *tierTargets, loose map[[32]byte]int64, opt rebalanceOptions) (packClass, string, tier, error) {
	p := st.packs[idx]
	f, err := openPackScan(p.path)
	var info packInfo
	var entries []packEntry
	if err == nil {
		defer f.Close()
		info, entries, err = statOpenedPack(p.path, f)
		if err == nil && filepath.Base(p.path) != info.id+packFileSuffix {
			err = fmt.Errorf("pack: file name does not match footer id %s", info.id)
		}
	}
	if err != nil || info.id != p.id {
		return packClass{}, "", 0, fmt.Errorf("pack %s changed or is unreadable (%v)", p.label(), err)
	}
	c := s.classifyPackEntries152(st, idx, tg, loose, entries)
	action, to := c.action()
	if c.deferred(action, opt.MinMisplacedPercent) {
		return c, "deferred", to, nil
	}
	if action == "move" && to == tierCold && opt.Compress && nativeColdRecords && p.native == 0 && probePackSample152(f, entries) {
		return c, "recode", to, nil
	}
	return c, action, to, nil
}

'''+s[j:]

pairs=[
    ("c, err := s.classifyPack(st, idx, tg, nil)","c, action, _, err := s.classifyRebalancePack152(st, idx, tg, nil, rebalanceOptions{Compress: opt.Compress})"),
    ("c, err := s.classifyPack(st, idx, tg, loose)","c, action, to, err := s.classifyRebalancePack152(st, idx, tg, loose, opt)"),
    ("c, err := s.classifyPack(cur, int32(idx), tg, loose)","c, action, to, err := s.classifyRebalancePack152(cur, int32(idx), tg, loose, opt)"),
    ("\t\taction, _ := s.rebalanceAction(p, c, rebalanceOptions{Compress: opt.Compress})\n",""),
    ("\t\taction, to := s.rebalanceAction(st.packs[idx], c, opt)\n",""),
    ("\t\taction, to := s.rebalanceAction(cur.packs[idx], c, opt)\n",""),
]
for a,b in pairs:
    assert s.count(a)==1,a
    s=s.replace(a,b,1)
dst.write_text(s)
