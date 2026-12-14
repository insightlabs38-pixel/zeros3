from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("func (s *Store) agRegroupLocked("),s.index("// agUngroup writes")
w=s[i:j]
p="\tbounded := ma2955Bounded.Load()"
assert w.count(p)==1
w=w.replace(p,p+"""
	budget := ma2960PrefixBytes.Load()
	if budget != 0 && (!bounded || !ma2956Direct.Load()) {
		return fmt.Errorf("mixed buffering requires the direct append path")
	}
	var prefix [][]byte
	var charge int64
	var spilled bool
""")
p="""		if bounded {
			digests = append(digests, sha256.Sum256(data))
		} else {"""
n="""		if bounded {
			cost := int64(len(data)) + 24 // charge slice headers, not an RSS cap
			if budget > 0 && !spilled && cost <= budget-charge {
				prefix = append(prefix, bytes.Clone(data))
				charge += cost
			} else {
				spilled = true
				digests = append(digests, sha256.Sum256(data))
			}
		} else {"""
assert w.count(p)==1
w=w.replace(p,n,1)
p="""				sha := moved[i]
				data, e :="""
n="""				if i < len(prefix) {
					data := prefix[i]
					prefix[i]=nil
					i++
					return data,nil
				}
				sha := moved[i]
				data, e :="""
assert w.count(p)==1
w=w.replace(p,n,1).replace("sha256.Sum256(data) != digests[i]", "sha256.Sum256(data) != digests[i-len(prefix)]")
s=s[:i]+"var ma2960PrefixBytes atomic.Int64\n\n"+w+s[j:]
Path(sys.argv[2]).write_text(s)
