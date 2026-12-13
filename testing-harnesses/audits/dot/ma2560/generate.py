from pathlib import Path
import sys
source = Path(sys.argv[1]).read_text()
begin = source.index("func (s *Store) verifyWholeObjects(")
end = source.index("// verifyWholeReuseBudget",begin)
old = source[begin:end]
stock = old[:old.index("// concatWholeMembers")] + old[old.index("// wholeCollect appends"):]
stock = stock.replace("verifyWholeObjects(", "ma2560OriginalWhole(").replace("wholeCollect(", "ma2560OriginalCollect(")
assert stock.count("ma2560OriginalCollect(") == 2
Path(sys.argv[3]).write_text('package main\nimport("crypto/sha256";"fmt";"maps";"slices";"sync")\n'+stock)
anchor = '\tn := len(m.ends)\n\tif len(*refBuf) < n {'
assert old.count(anchor)==1 and old.count("if skip || n == 1 && [32]byte(m.sums[:32]) == wantSum {")==1
new = old.replace(anchor, '''
	n := len(m.ends)
	// Reachability already checked this chunk. If its digest is
	// also the whole-object digest, both the valid and invalid
	// membership paths below would return without adding a member.
	if n == 1 && [32]byte(m.sums[:32]) == wantSum {
		return ms
	}
	if len(*refBuf) < n {'''.lstrip('\n')).replace("if skip || n == 1 && [32]byte(m.sums[:32]) == wantSum {","if skip {")
Path(sys.argv[2]).write_text(source[:begin]+new+source[end:])
