#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
variant=sys.argv[3]
assert variant in ("parallel","serial","both")
a=s.index("func (s *Store) copyAtTier("); b=s.index("\n// replacePacksTo",a)
part=s[a:b]
orig="func (s *Store) copyAtTier(sum [32]byte, t tier, skip map[int32]bool) error {"
assert part.count(orig)==1
part=part.replace(orig,orig+'''
	return s.copyAtTierH(sum,t,skip,nil)
}

// copyAtTierH uses the worker's existing last-pack reader. Candidate proof,
// error precedence and hot-loose fallback are identical to copyAtTier.
func (s *Store) copyAtTierH(sum [32]byte, t tier, skip map[int32]bool, h *packHandles) error {''')
assert part.count("st.readPacked(sum, loc)")==1
part=part.replace("st.readPacked(sum, loc)","st.readPackedH(sum, loc, h)")
s=s[:a]+part+s[b:]
if variant in ("parallel","both"):
    for caller in ("s.copyAtTier(req[i].sum, t, skip)","s.copyAtTier(c.sum, c.t, skip)"):
        assert s.count(caller)==1,caller
        s=s.replace(caller,caller.replace("copyAtTier(","copyAtTierH(")[:-1]+", h)")
if variant in ("serial","both"):
    old='''	for _, c := range redundantLoose {
		if err := s.copyAtTier(c.sum, c.t, nil); err != nil {'''
    assert s.count(old)==1
    a=s.index(old)
    b=s.index("\n\tfor t := tierWarm;",a)
    part=s[a:b]
    part=part.replace(old,'''	var tierProofHandles packHandles
	for _, c := range redundantLoose {
		if err := s.copyAtTierH(c.sum, c.t, nil, &tierProofHandles); err != nil {''')
    part=part.replace('return res, fmt.Errorf("tier rebalance: removing redundant loose chunk: %w", err)','tierProofHandles.close()\n\t\t\treturn res, fmt.Errorf("tier rebalance: removing redundant loose chunk: %w", err)')
    s=s[:a]+part+"\n\ttierProofHandles.close()"+s[b:]
Path(sys.argv[2]).write_text(s)
