from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type bagHeads struct {\n';assert s.count(a)==1;s=s.replace(a,a+' compareCount5417 int64\n')
a='func (h *bagHeads) Less(i, j int) bool {\n';assert s.count(a)==1;s=s.replace(a,a+' h.compareCount5417++\n');p.write_text(s)
