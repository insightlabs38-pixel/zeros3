#!/usr/bin/env python3
"""Extract the exact stock swap and produce an independent one-pass alternative."""
from pathlib import Path
import argparse
p=argparse.ArgumentParser()
p.add_argument("pristine")
p.add_argument("output")
p.add_argument("--probe",action="store_true")
a=p.parse_args()
s=Path(a.pristine).read_text()
lo=s.index("\tvar idx []int32\n\ts.retire.mu.Lock()\n",s.index("func (s *Store) maintSwap("))
end=s.index("\ts.retire.mu.Unlock()\n",lo)+len("\ts.retire.mu.Unlock()\n")
orig=s[lo:end]
assert orig.count("s.retire.")==3 and orig.count("carry.doomed")==1
assert orig.count("idx = append(idx, int32(i))")==1 and orig.count("e.swapped = true")==1
inside=orig.removeprefix("\tvar idx []int32\n\ts.retire.mu.Lock()\n").removesuffix("\ts.retire.mu.Unlock()\n")
inside=inside.replace("carry.doomed","doomed").replace("s.retire.m","pending")
sig='(st *packState, doomed []packUsage, pending map[[2]string]*retireEnt) []int32 {\n'
stock="func stockSwapOrdinals"+sig+"\tvar idx []int32\n"+inside+"\treturn idx\n}\n"
scan='''	// Use the old straight scan for narrow invocations. The wide path
	// only collects the current carry set, not unrelated retirees.
	if len(doomed) < 16 || len(st.packs) < 64 {
		var idx []int32
'''+''.join('\t'+line+'\n' for line in inside.splitlines())+'''		return idx
	}
	type identity struct {
		t tier
		id string
	}
	// Set e.swapped exactly where the old scan does, even for a pack that
	// has already disappeared. Only uncancelled current retirees qualify.
	chosen := make(map[identity]struct{}, len(doomed))
	for _, u := range doomed {
		e := pending[[2]string{u.Tier, u.ID}]
		if e == nil {
			continue
		}
		chosen[identity{u.tier, u.ID}] = struct{}{}
		e.swapped = true
	}
	if len(chosen) == 0 {
		return nil
	}
	var idx []int32
	for i,p := range st.packs {
		if _, match := chosen[identity{p.tier, p.id}]; match && !st.isGone(uint32(i)) {
			idx = append(idx, int32(i))
		}
	}
	return idx
}
'''
trial="func collectSwapOrdinals"+sig+scan
if a.probe:
 def type_field(name):
  at=s.index("type "+name+" struct {")
  return s[at:s.index("\n}\n",at)+3]
 types="\n".join(type_field(x) for x in ("packInfo","packUsage","retireEnt","packState"))
 # The following stand-ins are only for unused fields; preserve real
 # pack/usage layouts so the scan pays the actual field-stride cost.
 stub="package ma5024\nimport \"sync/atomic\"\ntype tier uint8\ntype locIndex struct{}\ntype packProblem struct{}\n"
 i=s.index("func (st *packState) isGone(")
 isgone=s[i:s.index("\n}\n",i)+3]
 code=stub+types+"\n"+isgone+"\n"+stock+"\n"+trial
else:
 # withoutPacks only consumes the ordinals as bitset writes. A different
 # ordinal order for large carries has no observable meaning.
 assert s.count("s.packSt.Store(st.withoutPacks(idx))")==1
 assert s.count("func (s *Store) maintSwap(")==1
 repl="\ts.retire.mu.Lock()\n\tidx := collectSwapOrdinals(st, carry.doomed, s.retire.m)\n\ts.retire.mu.Unlock()\n"
 i=s.index("// maintSwap takes the doomed packs")
 code=s[:i]+trial+"\n"+s[i:lo]+repl+s[end:]
Path(a.output).write_text(code)
