from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('ma2677','ma2680').replace('MA2677','MA2680')
needle='{"append", ma2680OldQuery}, {"sized", projectionQuery}'
assert s.count(needle)==1
s=s.replace(needle,'{"append", ma2680OldQuery}, {"unconditional", ma2680SizedQuery}, {"sparse-only", projectionQuery}')
needle='if !bytes.Equal(a, b) {'
assert s.count(needle)==1
s=s.replace(needle,'''c,e:=ma2680SizedQuery(entry,projectionBranchesRequest,req)
				mustOK(t,e)
				if !bytes.Equal(a, b)||!bytes.Equal(a,c) {''')
Path(sys.argv[2]).write_text(s)
