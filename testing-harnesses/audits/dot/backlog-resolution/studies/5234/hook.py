from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
old='\t\tt.Logf("actual native proof store='
new='\t\tall5234 = append(all5234, proof5234{raw:slices.Clone(wire), root:rd.root.Contents(),opt:RecordsRangeProofOptions{From:q[0],To:q[1]}})\n'+old
assert src.count(old)==1
Path(sys.argv[2]).write_text(src.replace(old,new))
