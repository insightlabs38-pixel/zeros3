from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
anchor='if a.refold {\n\t\t\ta.foldOrdinal(sha, want)\n\t\t}'
assert s.count(anchor)==1
s=s.replace(anchor,'if a.refold {\n\t\t\tif ma4394Stock.Load(){a.fold(sha,want,map[[32]byte]bool{})}else{a.foldOrdinal(sha,want)}\n\t\t}')
p.write_text(s)
